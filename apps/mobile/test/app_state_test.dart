import 'package:flutter_test/flutter_test.dart';
import 'package:tripmate/core/api/api_client.dart';
import 'package:tripmate/core/format.dart';
import 'package:tripmate/core/models/models.dart';
import 'package:tripmate/core/state/app_state.dart';

import 'support/fixtures.dart';

TripDraft draftFor(DateTime start) => TripDraft(
  name: 'Выходные в Нижнем',
  city: tripCities.first,
  startDate: start,
  endDate: start.add(const Duration(days: 2)),
  scheduleStart: '09:00',
  scheduleEnd: '21:00',
  meals: defaultMeals(),
  budgetMinorUnits: 900000,
  interests: const ['history'],
);

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  final today = dateOnly(DateTime.now());

  group('init', () {
    test('with no session there is nothing to load', () async {
      final backend = FakeBackend();
      final (state, _) = await makeState(backend);
      await state.init();

      expect(state.initializing, isFalse);
      expect(state.hasSession, isFalse);
      expect(state.user, isNull);
      expect(state.trips, isEmpty);
      expect(state.lastSynced, isNull);
      expect(backend.requests, isEmpty);
    });

    test('with a session it loads the trips and replaces the cache', () async {
      final backend = FakeBackend(
        trips: [
          tripJson(id: 2, startDate: today.add(const Duration(days: 20))),
          tripJson(id: 1, startDate: today.add(const Duration(days: 10))),
        ],
        user: userJson(id: 1),
      );
      final prefs = await sessionPrefs(trips: [tripJson(id: 9, name: 'Старая копия')]);
      final (state, _) = await makeState(backend, prefs: prefs);
      await state.init();

      expect(state.initializing, isFalse);
      expect(state.user!.id, 1);
      expect(state.trips.map((t) => t.id), [1, 2]);
      expect(state.tripsError, isNull);
      expect(state.offline, isFalse);
      expect(state.lastSynced, isNotNull);
      expect(backend.calls('GET', '/trips/1'), 1);
    });

    test('a network failure keeps the cached trips and flags offline', () async {
      final backend = FakeBackend(offline: true);
      final prefs = await sessionPrefs(trips: [tripJson(id: 9, name: 'Старая копия')]);
      final (state, _) = await makeState(backend, prefs: prefs);
      await state.init();

      expect(state.offline, isTrue);
      expect(state.trips.map((t) => t.id), [9]);
      expect(state.tripsError, contains('Не удаётся связаться'));
      expect(state.initializing, isFalse);
    });
  });

  group('refreshTrips', () {
    test('sorts future trips first by date and past trips last', () async {
      final backend = FakeBackend(
        trips: [
          tripJson(
            id: 1,
            startDate: today.subtract(const Duration(days: 40)),
            endDate: today.subtract(const Duration(days: 38)),
          ),
          tripJson(
            id: 2,
            startDate: today.add(const Duration(days: 20)),
            endDate: today.add(const Duration(days: 22)),
          ),
          tripJson(
            id: 3,
            startDate: today.add(const Duration(days: 5)),
            endDate: today.add(const Duration(days: 6)),
          ),
        ],
      );
      final (state, _) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();
      await state.refreshTrips();

      expect(state.trips.map((t) => t.id), [3, 2, 1]);
      expect(state.tripsLoading, isFalse);
      expect(state.tripsError, isNull);
    });

    test('a server error surfaces the message without throwing', () async {
      final backend = FakeBackend(tripsStatus: 500);
      final (state, _) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();

      expect(state.tripsError, 'Список поездок недоступен');
      expect(state.tripsLoading, isFalse);
      expect(state.offline, isFalse);
    });

    test('a later success clears the previous error', () async {
      final backend = FakeBackend(tripsStatus: 500);
      final (state, _) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();
      expect(state.tripsError, isNotNull);

      backend.tripsStatus = 200;
      backend.trips = [tripJson(id: 3)];
      await state.refreshTrips();

      expect(state.tripsError, isNull);
      expect(state.trips.single.id, 3);
    });

    test('without a profile it does nothing', () async {
      final backend = FakeBackend();
      final (state, _) = await makeState(backend);
      await state.init();
      await state.refreshTrips();

      expect(backend.requests, isEmpty);
      expect(state.tripsLoading, isFalse);
    });
  });

  group('profile', () {
    test('createProfile stores the session and loads the trips', () async {
      final backend = FakeBackend(trips: [tripJson(id: 11)], user: null);
      final (state, store) = await makeState(backend);
      await state.init();

      await state.createProfile(
        CreateProfileRequest(
          name: 'Алексей',
          surname: 'Бобков',
          username: 'alexey',
          birthDate: '2010-05-01',
          email: 'alexey@example.com',
          phoneNumber: '+7 900 000-00-00',
          password: 'strong-password',
        ),
      );

      expect(state.user!.id, 7);
      expect(store.load().user!.username, 'alexey');
      expect(backend.calls('GET', '/trips/7'), 1);
      expect(state.trips.single.id, 11);
    });

    test('connectExistingProfile fetches the profile and trips', () async {
      final backend = FakeBackend(trips: [tripJson(id: 4)], user: userJson(id: 4));
      final (state, store) = await makeState(backend);
      await state.init();

      await state.connectExistingProfile(4);

      expect(state.user!.id, 4);
      expect(store.load().user!.id, 4);
      expect(state.trips.single.id, 4);
    });

    test('a missing profile surfaces the server message', () async {
      final backend = FakeBackend(user: null);
      final (state, _) = await makeState(backend);
      await state.init();

      await expectLater(
        state.connectExistingProfile(404),
        throwsA(isA<ApiException>()),
      );
      expect(state.user, isNull);
    });
  });

  group('trips', () {
    test('createTrip keeps the list sorted and saves the cache', () async {
      final backend = FakeBackend(
        trips: [
          tripJson(
            id: 1,
            startDate: today.add(const Duration(days: 20)),
            endDate: today.add(const Duration(days: 22)),
          ),
        ],
      );
      final (state, store) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();

      final created = await state.createTrip(
        draftFor(today.add(const Duration(days: 3))),
      );

      expect(created.id, backend.nextTripId - 1);
      expect(state.trips.first.id, created.id);
      expect(state.trips, hasLength(2));
      expect(state.offline, isFalse);
      expect(store.load().trips, hasLength(2));
    });

    test('a create failure throws and leaves the list alone', () async {
      final backend = FakeBackend(createTripStatus: 409);
      final (state, _) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();

      await expectLater(
        state.createTrip(draftFor(today.add(const Duration(days: 3)))),
        throwsA(isA<ApiException>()),
      );
      expect(state.trips, isEmpty);
    });

    test('createTrip without a profile throws instead of posting as owner 0', () async {
      final backend = FakeBackend();
      final (state, _) = await makeState(backend);
      await state.init();

      await expectLater(
        state.createTrip(draftFor(today.add(const Duration(days: 3)))),
        throwsA(isA<ApiException>()),
      );
      expect(backend.requests, isEmpty);
    });

    test('deleteTrip removes the trip and its cached plan', () async {
      final backend = FakeBackend(
        trips: [
          tripJson(id: 1, startDate: today.add(const Duration(days: 3))),
          tripJson(id: 2, startDate: today.add(const Duration(days: 30))),
        ],
      );
      final (state, _) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();
      await state.loadRoutes(1);

      await state.deleteTrip(state.trips.first);

      expect(state.trips.map((t) => t.id), [2]);
      expect(state.routeState(1).plans, isEmpty);
      expect(backend.calls('DELETE', '/trips/1/1'), 1);
    });

    test('a failed delete keeps the trip', () async {
      final backend = FakeBackend(
        trips: [tripJson(id: 1)],
        deleteStatus: 500,
      );
      final (state, _) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();

      await expectLater(
        state.deleteTrip(state.trips.single),
        throwsA(isA<ApiException>()),
      );
      expect(state.trips, hasLength(1));
    });
  });

  group('routes', () {
    test('loadRoutes stores plans and trusts the cache on repeat', () async {
      final backend = FakeBackend(routes: {
        1: [routeJson(id: 1)],
      });
      final (state, _) = await makeState(backend);
      await state.init();

      await state.loadRoutes(1);
      expect(state.routeState(1).status, RouteLoadStatus.ready);
      expect(state.routeState(1).plans, hasLength(1));
      expect(state.routeState(1).latest!.days.single.stops, hasLength(2));

      final before = backend.calls('GET', '/routes/1');
      await state.loadRoutes(1);
      expect(backend.calls('GET', '/routes/1'), before);

      await state.loadRoutes(1, force: true);
      expect(backend.calls('GET', '/routes/1'), before + 1);
    });

    test('an error keeps the plans already known', () async {
      final backend = FakeBackend(routes: {
        1: [routeJson(id: 1)],
      });
      final (state, _) = await makeState(backend);
      await state.init();
      await state.loadRoutes(1);

      backend.routesStatus = 500;
      await state.loadRoutes(1, force: true);

      expect(state.routeState(1).status, RouteLoadStatus.error);
      expect(state.routeState(1).error, contains('Планы недоступны'));
      expect(state.routeState(1).plans, hasLength(1));
    });

    test('generateRoute puts the new plan first', () async {
      final backend = FakeBackend(
        trips: [tripJson(id: 1)],
        routes: {
          1: [routeJson(id: 1)],
        },
        user: userJson(id: 1),
      );
      final (state, _) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();
      await state.loadRoutes(1);

      final plan = await state.generateRoute(state.trips.single);

      expect(plan!.id, backend.nextRouteId - 1);
      expect(state.routeState(1).plans.first.id, plan.id);
      expect(state.routeState(1).status, RouteLoadStatus.ready);
      expect(backend.calls('POST', '/routes/1/1'), 1);
    });

    test('a failed generation reports the error and keeps the old plan', () async {
      final backend = FakeBackend(
        trips: [tripJson(id: 1)],
        routes: {
          1: [routeJson(id: 1)],
        },
        user: userJson(id: 1),
        generateStatus: 500,
      );
      final (state, _) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();
      await state.loadRoutes(1);

      await expectLater(
        state.generateRoute(state.trips.single),
        throwsA(isA<ApiException>()),
      );
      expect(state.routeState(1).status, RouteLoadStatus.error);
      expect(state.routeState(1).plans, hasLength(1));
    });

    test('generateRoute without a profile does nothing', () async {
      final backend = FakeBackend(trips: [tripJson(id: 1)]);
      final (state, _) = await makeState(backend);
      await state.init();

      final trip = Trip.fromJson(tripJson(id: 1));
      expect(await state.generateRoute(trip), isNull);
      expect(backend.requests, isEmpty);
    });
  });

  group('offline plans', () {
    test('a cached plan opens instantly and is refreshed in the background', () async {
      final backend = FakeBackend(routes: {
        1: [routeJson(id: 2)],
      });
      final prefs = await sessionPrefs(plans: {1: [routeJson(id: 1)]});
      final (state, _) = await makeState(backend, prefs: prefs);
      await state.init();

      final cached = state.routeState(1);
      expect(cached.cached, isTrue);
      expect(cached.plans.single.id, 1);

      await state.loadRoutes(1);
      final fresh = state.routeState(1);
      expect(fresh.cached, isFalse);
      expect(fresh.status, RouteLoadStatus.ready);
      expect(fresh.plans.single.id, 2);
    });

    test('an offline open keeps the cached plan and reports the error', () async {
      final backend = FakeBackend(offline: true);
      final prefs = await sessionPrefs(plans: {1: [routeJson(id: 1)]});
      final (state, _) = await makeState(backend, prefs: prefs);
      await state.init();

      await state.loadRoutes(1);

      expect(state.routeState(1).status, RouteLoadStatus.error);
      expect(state.routeState(1).cached, isTrue);
      expect(state.routeState(1).plans.single.id, 1);
    });

    test('a generated plan is written to the cache', () async {
      final backend = FakeBackend(
        trips: [tripJson(id: 1)],
        user: userJson(id: 1),
      );
      final (state, store) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();

      final plan = await state.generateRoute(state.trips.single);

      expect(store.load().plans[1]!.first.id, plan!.id);
    });

    test('deleteTrip drops the cached plan', () async {
      final backend = FakeBackend(trips: [tripJson(id: 1)]);
      final prefs = await sessionPrefs(
        trips: [tripJson(id: 1)],
        plans: {1: [routeJson()]},
      );
      final (state, store) = await makeState(backend, prefs: prefs);
      await state.init();
      expect(store.load().plans, isNotEmpty);

      await state.deleteTrip(state.trips.single);

      expect(store.load().plans, isEmpty);
    });

    test('switching server drops cached plans', () async {
      final backend = FakeBackend();
      final prefs = await sessionPrefs(plans: {1: [routeJson()]});
      final (state, store) = await makeState(backend, prefs: prefs);
      await state.init();

      await state.updateBaseUrl('http://another.test/api/v1');

      expect(store.load().plans, isEmpty);
      expect(state.routeState(1).plans, isEmpty);
    });
  });

  group('settings', () {
    test('updateBaseUrl normalises the address, saves it and forgets routes', () async {
      final backend = FakeBackend(
        routes: {
          1: [routeJson(id: 1)],
        },
        trips: [tripJson(id: 1)],
        user: userJson(id: 1),
      );
      final (state, store) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();
      await state.loadRoutes(1);

      await state.updateBaseUrl('tripmate.test:8080/');

      expect(store.load().baseUrl, 'http://tripmate.test:8080/api/v1');
      expect(
        backend.requests.last.url.toString(),
        'http://tripmate.test:8080/api/v1/trips/1',
      );
      expect(state.routeState(1).plans, isEmpty);
    });

    test('updateBaseUrl refreshes the trips when a profile exists', () async {
      final backend = FakeBackend(
        trips: [tripJson(id: 1)],
        user: userJson(id: 1),
      );
      final (state, _) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();
      final before = backend.calls('GET', '/trips/1');

      await state.updateBaseUrl('http://another.test/api/v1');

      expect(backend.calls('GET', '/trips/1'), before + 1);
    });

    test('signOut forgets the session and everything loaded', () async {
      final backend = FakeBackend(
        trips: [tripJson(id: 1)],
        user: userJson(id: 1),
      );
      final (state, store) = await makeState(backend, prefs: await sessionPrefs());
      await state.init();
      await state.loadRoutes(1);

      await state.signOut();

      expect(state.hasSession, isFalse);
      expect(state.trips, isEmpty);
      expect(state.routeState(1).plans, isEmpty);
      expect(state.tripsError, isNull);
      expect(state.offline, isFalse);
      expect(store.load().user, isNull);
      expect(store.load().trips, isEmpty);
      expect(store.load().baseUrl, testBaseUrl);
    });
  });
}
