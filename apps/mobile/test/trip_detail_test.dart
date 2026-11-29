import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:tripmate/core/format.dart';
import 'package:tripmate/core/state/app_state.dart';
import 'package:tripmate/features/trip_detail/trip_detail_screen.dart';
import 'package:tripmate/features/trips/trips_screen.dart';

import 'support/fixtures.dart';

const tripName = 'Три дня в Нижнем';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  final today = dateOnly(DateTime.now());

  Future<AppState> detailState(
    FakeBackend backend, {
    Map<String, Object>? prefs,
  }) async {
    final (state, _) = await makeState(backend, prefs: prefs ?? await sessionPrefs());
    await state.init();
    return state;
  }

  Future<void> openDetail(WidgetTester tester, AppState state) async {
    await pumpScreen(tester, state, TripsScreen(onCreateTrip: () {}, onOpenProfile: () {}));
    await tester.pumpAndSettle();
    await tester.tap(find.text(tripName).first);
    await tester.pumpAndSettle();
    expect(find.byType(TripDetailScreen), findsOneWidget);
  }

  testWidgets('a saved plan shows its days and stops', (tester) async {
    final backend = FakeBackend(
      trips: [tripJson(id: 1, name: tripName, startDate: today.add(const Duration(days: 3)))],
      routes: {1: [routeJson(id: 1)]},
      user: userJson(id: 1),
    );
    final state = await detailState(backend);

    await openDetail(tester, state);

    expect(find.textContaining('День 1'), findsOneWidget);
    expect(find.text('Нижегородский кремль'), findsOneWidget);
    expect(find.text('Чкаловская лестница'), findsOneWidget);
    expect(find.textContaining('2 места'), findsOneWidget);
    expect(find.text('Пересобрать'), findsOneWidget);
  });

  testWidgets('sharing copies the day-by-day plan', (tester) async {
    final calls = <MethodCall>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        calls.add(call);
        return null;
      },
    );
    addTearDown(() {
      tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
        SystemChannels.platform,
        null,
      );
    });

    final backend = FakeBackend(
      trips: [tripJson(id: 1, name: tripName, startDate: today.add(const Duration(days: 3)))],
      routes: {1: [routeJson(id: 1)]},
      user: userJson(id: 1),
    );
    final state = await detailState(backend);

    await openDetail(tester, state);
    await tester.tap(find.byTooltip('Поделиться планом'));
    await tester.pump();

    final copied = calls.where((c) => c.method == 'Clipboard.setData').toList();
    expect(copied, hasLength(1));
    final text = (copied.single.arguments as Map)['text'] as String;
    expect(text, contains(tripName));
    expect(text, contains('День 1'));
    expect(text, contains('Нижегородский кремль'));
    expect(find.text('План скопирован. Отправьте его друзьям.'), findsOneWidget);
  });

  testWidgets('an empty trip offers to build its first plan', (tester) async {
    final backend = FakeBackend(
      trips: [tripJson(id: 1, name: tripName, startDate: today.add(const Duration(days: 3)))],
      user: userJson(id: 1),
    );
    final state = await detailState(backend);

    await openDetail(tester, state);

    expect(find.text('План ещё не собран'), findsOneWidget);
    await tester.tap(find.text('Собрать маршрут'));
    await tester.pumpAndSettle();

    expect(find.text('План готов.'), findsOneWidget);
    expect(find.text('Нижегородский кремль'), findsOneWidget);
    expect(backend.calls('POST', '/routes/1/1'), 1);
  });

  testWidgets('a plan built before the last edit is flagged as stale', (tester) async {
    final backend = FakeBackend(
      trips: [
        tripJson(
          id: 1,
          name: tripName,
          startDate: today.add(const Duration(days: 3)),
        )..['version'] = 2,
      ],
      routes: {1: [routeJson(id: 1, tripVersion: 1)]},
      user: userJson(id: 1),
    );
    final state = await detailState(backend);

    await openDetail(tester, state);

    expect(find.text('План устарел'), findsOneWidget);
    expect(find.text('Обновить'), findsOneWidget);
    expect(find.text('Пересобрать'), findsNothing);
  });

  testWidgets('rebuilding asks first, then replaces the plan', (tester) async {
    final backend = FakeBackend(
      trips: [tripJson(id: 1, name: tripName, startDate: today.add(const Duration(days: 3)))],
      routes: {1: [routeJson(id: 1)]},
      user: userJson(id: 1),
    );
    final state = await detailState(backend);
    await openDetail(tester, state);

    await tester.tap(find.text('Пересобрать'));
    await tester.pumpAndSettle();
    expect(find.text('Пересобрать план?'), findsOneWidget);

    await tester.tap(find.text('Оставить'));
    await tester.pumpAndSettle();
    expect(backend.calls('POST', '/routes/1/1'), 0);

    await tester.tap(find.text('Пересобрать'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Пересобрать'));
    await tester.pumpAndSettle();

    expect(backend.calls('POST', '/routes/1/1'), 1);
    expect(state.routeState(1).plans.first.id, backend.nextRouteId - 1);
  });

  testWidgets('deleting a trip confirms, removes it and returns home', (tester) async {
    final backend = FakeBackend(
      trips: [tripJson(id: 1, name: tripName, startDate: today.add(const Duration(days: 3)))],
      routes: {1: [routeJson(id: 1)]},
      user: userJson(id: 1),
    );
    final state = await detailState(backend);
    await openDetail(tester, state);

    await tester.tap(find.byTooltip('Ещё'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Удалить поездку'));
    await tester.pumpAndSettle();
    expect(find.text('Удалить поездку?'), findsOneWidget);

    await tester.tap(find.text('Удалить'));
    await tester.pumpAndSettle();

    expect(state.trips, isEmpty);
    expect(backend.calls('DELETE', '/trips/1/1'), 1);
    expect(find.byType(TripDetailScreen), findsNothing);
    expect(find.text('Пока нет поездок'), findsOneWidget);
  });

  testWidgets('a failed load shows the server message and retries', (tester) async {
    final backend = FakeBackend(
      trips: [tripJson(id: 1, name: tripName, startDate: today.add(const Duration(days: 3)))],
      routesStatus: 500,
      user: userJson(id: 1),
    );
    final state = await detailState(backend);
    await openDetail(tester, state);

    expect(find.text('Планы недоступны'), findsOneWidget);

    backend.routesStatus = 200;
    backend.routes[1] = [routeJson(id: 1)];
    await tester.tap(find.text('Повторить'));
    await tester.pumpAndSettle();

    expect(find.text('Нижегородский кремль'), findsOneWidget);
  });

  testWidgets('a cached plan still opens while the server is down', (tester) async {
    final backend = FakeBackend(offline: true);
    final prefs = await sessionPrefs(
      trips: [tripJson(id: 1, name: tripName, startDate: today.add(const Duration(days: 3)))],
      plans: {1: [routeJson(id: 1)]},
    );
    final state = await detailState(backend, prefs: prefs);

    await openDetail(tester, state);

    expect(find.text('Нижегородский кремль'), findsOneWidget);
    expect(find.textContaining('Не удаётся связаться'), findsOneWidget);
    expect(find.text('Нижегородский кремль'), findsOneWidget);
  });
}
