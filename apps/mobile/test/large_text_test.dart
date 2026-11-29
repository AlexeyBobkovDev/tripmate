import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:tripmate/core/format.dart';
import 'package:tripmate/features/onboarding/welcome_screen.dart';
import 'package:tripmate/features/profile/profile_screen.dart';
import 'package:tripmate/features/shell/home_shell.dart';
import 'package:tripmate/features/trip_detail/trip_detail_screen.dart';
import 'package:tripmate/features/trips/create_trip_screen.dart';
import 'package:tripmate/features/trips/trips_screen.dart';

import 'support/fixtures.dart';

/// Russian labels are long; 30 % larger type is what a phone shows with the
/// accessibility slider part-way up. Nothing may clip or overflow there.
void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  final today = dateOnly(DateTime.now());

  Future<dynamic> stateWithTrips() async {
    final backend = FakeBackend(
      trips: [
        tripJson(
          id: 1,
          name: 'Три дня в Нижнем Новгороде',
          startDate: today.add(const Duration(days: 3)),
        ),
        tripJson(
          id: 2,
          name: 'Прошлогодняя поездка',
          startDate: today.subtract(const Duration(days: 400)),
          endDate: today.subtract(const Duration(days: 398)),
        ),
      ],
      routes: {1: [routeJson(id: 1)]},
      user: userJson(id: 1, name: 'Алексей', surname: 'Бобков'),
    );
    final (state, _) = await makeState(backend, prefs: await sessionPrefs());
    await state.init();
    return state;
  }

  Future<void> noOverflow(WidgetTester tester) async {
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
  }

  testWidgets('welcome survives large type', (tester) async {
    final state = await stateWithTrips();
    await pumpScreen(tester, state, const WelcomeScreen(), textScale: 1.3);
    await noOverflow(tester);
  });

  testWidgets('trips list survives large type', (tester) async {
    final state = await stateWithTrips();
    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () {}, onOpenProfile: () {}),
      textScale: 1.3,
    );
    await noOverflow(tester);
  });

  testWidgets('trip detail survives large type', (tester) async {
    final state = await stateWithTrips();
    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () {}, onOpenProfile: () {}),
      textScale: 1.3,
    );
    await noOverflow(tester);

    await tester.tap(find.textContaining('Три дня').first);
    await tester.pumpAndSettle();
    expect(find.byType(TripDetailScreen), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('create form survives large type', (tester) async {
    final state = await stateWithTrips();
    await pumpScreen(tester, state, const CreateTripScreen(), textScale: 1.3);
    await noOverflow(tester);
  });

  testWidgets('profile survives large type', (tester) async {
    final state = await stateWithTrips();
    await pumpScreen(tester, state, const ProfileScreen(), textScale: 1.3);
    await noOverflow(tester);
  });

  testWidgets('home shell survives large type', (tester) async {
    final state = await stateWithTrips();
    await pumpScreen(tester, state, const HomeShell(), textScale: 1.3);
    await noOverflow(tester);
  });

  testWidgets('trips list still works on a small phone', (tester) async {
    final state = await stateWithTrips();
    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () {}, onOpenProfile: () {}),
      size: const Size(320, 640),
    );
    await noOverflow(tester);
    expect(find.textContaining('Три дня'), findsWidgets);
  });
}
