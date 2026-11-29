import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:tripmate/app_scope.dart';
import 'package:tripmate/core/api/api_client.dart';
import 'package:tripmate/core/session/session_store.dart';
import 'package:tripmate/core/state/app_state.dart';
import 'package:tripmate/core/theme/theme.dart';
import 'package:tripmate/features/onboarding/create_profile_screen.dart';
import 'package:tripmate/features/onboarding/welcome_screen.dart';
import 'package:tripmate/features/shell/home_shell.dart';
import 'package:tripmate/features/trips/trips_screen.dart';

Future<AppState> buildState() async {
  SharedPreferences.setMockInitialValues({});
  final prefs = await SharedPreferences.getInstance();
  return AppState(
    api: ApiClient(baseUrl: 'http://127.0.0.1:1'),
    store: SessionStore(prefs),
  );
}

Future<void> pumpScreen(
  WidgetTester tester,
  AppState state,
  Widget home, {
  Size size = const Size(390, 844),
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    AppScope(
      state: state,
      child: MaterialApp(
        theme: buildAppTheme(Brightness.light),
        locale: const Locale('ru'),
        supportedLocales: const [Locale('ru')],
        localizationsDelegates: GlobalMaterialLocalizations.delegates,
        home: home,
      ),
    ),
  );
  await tester.pump();
}

void main() {
  testWidgets('welcome screen shows the promise and opens connect dialog', (
    tester,
  ) async {
    final state = await buildState();
    await pumpScreen(tester, state, const WelcomeScreen());

    expect(find.textContaining('Три дня.'), findsOneWidget);
    expect(find.text('Спланировать поездку'), findsOneWidget);
    expect(find.textContaining('Нижний Новгород'), findsWidgets);
    expect(find.byType(SingleChildScrollView), findsNothing);

    await tester.tap(find.text('У меня уже есть профиль'));
    await tester.pumpAndSettle();

    expect(find.text('Подключиться к профилю'), findsOneWidget);
    expect(find.text('Номер профиля'), findsOneWidget);
  });

  testWidgets('welcome screen fits a short phone without scrolling', (
    tester,
  ) async {
    final state = await buildState();
    await pumpScreen(
      tester,
      state,
      const WelcomeScreen(),
      size: const Size(360, 600),
    );
    await tester.pumpAndSettle();

    expect(tester.takeException(), isNull);
    expect(find.text('Спланировать поездку'), findsOneWidget);
  });

  testWidgets('profile form refuses empty input', (tester) async {
    final state = await buildState();
    await pumpScreen(tester, state, const CreateProfileScreen());

    await tester.tap(find.text('Далее'));
    await tester.pumpAndSettle();

    expect(find.text('Обязательное поле.'), findsNWidgets(2));
    expect(find.text('Придумайте никнейм.'), findsOneWidget);
  });

  testWidgets('profile form moves to contacts and validates the email', (
    tester,
  ) async {
    final state = await buildState();
    await pumpScreen(
      tester,
      state,
      const CreateProfileScreen(),
      size: const Size(390, 900),
    );

    await tester.enterText(find.widgetWithText(TextFormField, 'Имя'), 'Alexey');
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Фамилия'),
      'Bobkov',
    );
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Никнейм'),
      'alexey',
    );
    await tester.tap(find.text('Выберите дату'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Выбрать'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Далее'));
    await tester.pumpAndSettle();

    expect(find.text('Как с вами связаться'), findsOneWidget);

    await tester.tap(find.text('Создать профиль'));
    await tester.pumpAndSettle();

    expect(find.text('Укажите почту.'), findsOneWidget);
  });

  testWidgets('shell renders trips for a saved session', (tester) async {
    SharedPreferences.setMockInitialValues({
      'tripmate.base_url': 'http://127.0.0.1:1/api/v1',
      'tripmate.user': jsonEncode({
        'id': 1,
        'name': 'Alexey',
        'surname': 'Bobkov',
        'username': 'alexey',
        'birth_date': '2010-02-28',
        'email': 'alexey@example.com',
        'phone_number': '+79990746978',
        'description': null,
      }),
      'tripmate.trips': jsonEncode([]),
    });
    final prefs = await SharedPreferences.getInstance();
    final state = AppState(
      api: ApiClient(baseUrl: 'http://127.0.0.1:1'),
      store: SessionStore(prefs),
    );
    await state.init();
    await tester.pumpWidget(
      AppScope(
        state: state,
        child: MaterialApp(
          theme: buildAppTheme(Brightness.light),
          locale: const Locale('ru'),
          supportedLocales: const [Locale('ru')],
          localizationsDelegates: GlobalMaterialLocalizations.delegates,
          home: const HomeShell(),
        ),
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 300));

    expect(tester.takeException(), isNull);
    expect(find.text('Ваши поездки'), findsOneWidget);
  });

  testWidgets('empty trips screen offers the first trip', (tester) async {
    final state = await buildState();
    var started = 0;
    await pumpScreen(
      tester,
      state,
      TripsScreen(onCreateTrip: () => started++, onOpenProfile: () {}),
    );

    expect(find.text('Ваши поездки'), findsOneWidget);
    expect(find.text('Пока нет поездок'), findsOneWidget);

    await tester.tap(find.text('Спланировать первую поездку'));
    expect(started, 1);
  });
}
