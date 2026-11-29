import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:tripmate/core/models/models.dart';
import 'package:tripmate/core/session/session_store.dart';

import 'support/fixtures.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  Future<SessionStore> storeWith([Map<String, Object> prefs = const {}]) async {
    SharedPreferences.setMockInitialValues(prefs);
    return SessionStore(await SharedPreferences.getInstance());
  }

  test('an empty install loads a blank snapshot', () async {
    final snapshot = (await storeWith()).load();
    expect(snapshot.baseUrl, '');
    expect(snapshot.user, isNull);
    expect(snapshot.trips, isEmpty);
    expect(snapshot.syncedAt, isNull);
  });

  test('the session, the server and the cached trips survive a restart', () async {
    final prefs = await sessionPrefs(
      user: userJson(id: 4, name: 'Мария'),
      trips: [tripJson(id: 2, ownerId: 4)],
    );

    final snapshot = (await storeWith(prefs)).load();
    expect(snapshot.baseUrl, testBaseUrl);
    expect(snapshot.user!.id, 4);
    expect(snapshot.user!.fullName, 'Мария Бобков');
    expect(snapshot.trips.single.id, 2);
    expect(snapshot.trips.single.name, 'Три дня в Нижнем');
    expect(snapshot.syncedAt, DateTime(2026, 11, 20, 12));
  });

  test('saveTrips replaces the cache and stamps the sync time', () async {
    final store = await storeWith();
    final trips = Trip.listFromJson([tripJson(id: 5), tripJson(id: 6)]);
    await store.saveTrips(trips, DateTime(2026, 11, 29, 9, 15));

    final snapshot = store.load();
    expect(snapshot.trips.map((t) => t.id), [5, 6]);
    expect(snapshot.syncedAt, DateTime(2026, 11, 29, 9, 15));

    await store.saveTrips([trips.first], DateTime(2026, 11, 30));
    expect(store.load().trips.map((t) => t.id), [5]);
  });

  test('saveBaseUrl trims nothing but the next load sees it', () async {
    final store = await storeWith();
    await store.saveBaseUrl('http://example.test/api/v1');
    expect(store.load().baseUrl, 'http://example.test/api/v1');
  });

  test('saveUser stores the profile and its id', () async {
    final store = await storeWith();
    await store.saveSession(4, UserProfile.fromJson(userJson(id: 4)));
    await store.saveUser(UserProfile.fromJson(userJson(id: 8, name: 'Иван')));

    final snapshot = store.load();
    expect(snapshot.user!.id, 8);
    expect(snapshot.user!.name, 'Иван');
  });

  test('corrupt profile JSON degrades to no profile', () async {
    final store = await storeWith({'tripmate.user': '{not json'});
    expect(store.load().user, isNull);
  });

  test('corrupt cached trips degrade to an empty list', () async {
    final store = await storeWith({'tripmate.trips': 'nope'});
    expect(store.load().trips, isEmpty);
  });

  test('profile JSON of the wrong shape degrades to no profile', () async {
    final store = await storeWith({'tripmate.user': jsonEncode([1, 2, 3])});
    expect(store.load().user, isNull);
  });

  test('cached trips of the wrong shape degrade to an empty list', () async {
    final store = await storeWith({'tripmate.trips': jsonEncode(42)});
    expect(store.load().trips, isEmpty);
  });

  test('clearSession forgets the profile and trips but keeps the server', () async {
    final prefs = await sessionPrefs(
      trips: [tripJson()],
    );
    final store = await storeWith(prefs);
    await store.clearSession();

    final snapshot = store.load();
    expect(snapshot.baseUrl, testBaseUrl);
    expect(snapshot.user, isNull);
    expect(snapshot.trips, isEmpty);
    expect(snapshot.syncedAt, isNull);
  });

  test('the latest plans survive a restart with their stops', () async {
    final prefs = await sessionPrefs(plans: {1: [routeJson(id: 8)]});
    final snapshot = (await storeWith(prefs)).load();

    final plan = snapshot.plans[1]!.single;
    expect(plan.id, 8);
    expect(plan.days.single.stops, hasLength(2));
    expect(plan.days.single.legs.single.durationMinutes, 12);
    expect(plan.days.single.stops.first.openingHours, hasLength(1));
    expect(plan.days.single.stops.first.websiteUrl, 'https://nn-kremlin.ru');
  });

  test('corrupt plan JSON degrades to no plans', () async {
    final store = await storeWith({'tripmate.plans': '{oops'});
    expect(store.load().plans, isEmpty);
  });

  test('saving an empty plan map removes the key', () async {
    final prefs = await sessionPrefs(plans: {1: [routeJson()]});
    final store = await storeWith(prefs);
    expect(store.load().plans, isNotEmpty);

    await store.savePlans(const {});
    expect(store.load().plans, isEmpty);
  });

  test('clearSession forgets cached plans too', () async {
    final prefs = await sessionPrefs(plans: {1: [routeJson()]});
    final store = await storeWith(prefs);
    await store.clearSession();
    expect(store.load().plans, isEmpty);
  });

  test('an unreadable sync stamp loads as null', () async {
    final store = await storeWith({'tripmate.synced_at': 'yesterday'});
    expect(store.load().syncedAt, isNull);
  });
}
