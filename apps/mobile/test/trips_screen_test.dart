import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:tripmate/core/format.dart';
import 'package:tripmate/core/state/app_state.dart';
import 'package:tripmate/features/trip_detail/trip_detail_screen.dart';
import 'package:tripmate/features/trips/trips_screen.dart';

import 'support/fixtures.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  final today = dateOnly(DateTime.now());

  Future<(FakeBackend, AppState)> loaded(
    List<Map<String, dynamic>> trips,
  ) async {
    final backend = FakeBackend(trips: trips, user: userJson(id: 1));
    final (state, _) = await makeState(backend, prefs: await sessionPrefs());
    await state.init();
    return (backend, state);
  }

  testWidgets('an empty account invites the first trip', (tester) async {
    final (_, state) = await loaded([]);
    var created = 0;

    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () => created++, onOpenProfile: () {}),
    );
    await tester.pumpAndSettle();

    expect(find.text('Пока нет поездок'), findsOneWidget);
    expect(find.text('Спланировать первую поездку'), findsOneWidget);

    await tester.tap(find.text('Спланировать первую поездку'));
    expect(created, 1);
  });

  testWidgets('the greeting uses the profile name', (tester) async {
    final (_, state) = await loaded([]);
    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () {}, onOpenProfile: () {}),
    );
    await tester.pumpAndSettle();

    expect(find.textContaining('Алексей'), findsOneWidget);
    expect(find.text('АБ'), findsOneWidget);
  });

  testWidgets('trips split into nearest, other and past', (tester) async {
    final (_, state) = await loaded([
      tripJson(id: 1, name: 'Ближайшая поездка', startDate: today.add(const Duration(days: 3))),
      tripJson(id: 2, name: 'Летняя поездка', startDate: today.add(const Duration(days: 40))),
      tripJson(
        id: 3,
        name: 'Прошлогодняя поездка',
        startDate: today.subtract(const Duration(days: 400)),
        endDate: today.subtract(const Duration(days: 398)),
      ),
    ]);

    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () {}, onOpenProfile: () {}),
    );
    await tester.pumpAndSettle();

    expect(find.text('БЛИЖАЙШАЯ ПОЕЗДКА'), findsOneWidget);
    expect(find.text('Ближайшая поездка'), findsOneWidget);
    expect(find.text('Другие поездки'), findsOneWidget);
    expect(find.text('Летняя поездка'), findsOneWidget);

    await tester.scrollUntilVisible(
      find.text('Прошлогодняя поездка'),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    expect(find.text('ПРОШЕДШИЕ ПОЕЗДКИ'), findsOneWidget);
    expect(find.text('Прошлогодняя поездка'), findsOneWidget);
    expect(find.text('Плана пока нет'), findsWidgets);
  });

  testWidgets('tapping a postcard opens the trip', (tester) async {
    final semantics = tester.ensureSemantics();
    final (backend, state) = await loaded([
      tripJson(id: 1, name: 'Поездка на выходные', startDate: today.add(const Duration(days: 3))),
    ]);
    backend.routes[1] = [routeJson(id: 1)];

    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () {}, onOpenProfile: () {}),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Поездка на выходные'));
    await tester.pumpAndSettle();

    expect(find.byType(TripDetailScreen), findsOneWidget);
    expect(find.text('ПЛАН ПОЕЗДКИ'), findsOneWidget);
    semantics.dispose();
  });

  testWidgets('an offline sync shows the cached trip and a retry', (tester) async {
    final backend = FakeBackend(offline: true);
    final (state, _) = await makeState(
      backend,
      prefs: await sessionPrefs(trips: [tripJson(id: 9, name: 'Сохранённая поездка')]),
    );
    await state.init();

    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () {}, onOpenProfile: () {}),
    );
    await tester.pumpAndSettle();

    expect(
      find.textContaining('Нет сети — показан сохранённый план'),
      findsOneWidget,
    );
    expect(find.text('Сохранённая поездка'), findsOneWidget);

    backend.offline = false;
    backend.trips = [tripJson(id: 9, name: 'Сохранённая поездка')];
    await tester.tap(find.text('Повторить'));
    await tester.pumpAndSettle();

    expect(find.text('Сохранённая поездка'), findsOneWidget);
    expect(state.offline, isFalse);
  });

  testWidgets('the profile avatar is tappable', (tester) async {
    final (_, state) = await loaded([]);
    var openedProfile = 0;

    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () {}, onOpenProfile: () => openedProfile++),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('АБ'));
    expect(openedProfile, 1);
  });
}
