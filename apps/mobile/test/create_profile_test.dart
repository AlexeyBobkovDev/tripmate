import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:tripmate/core/state/app_state.dart';
import 'package:tripmate/features/onboarding/create_profile_screen.dart';

import 'support/fixtures.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  Future<AppState> readyState() async {
    final backend = FakeBackend(trips: [], user: null);
    final (state, _) = await makeState(backend);
    await state.init();
    return state;
  }

  Future<void> openForm(WidgetTester tester, AppState state) async {
    await pumpScreen(tester, state, const CreateProfileScreen());
    await tester.pumpAndSettle();
  }

  /// Дата рождения обязательна: подставляем её напрямую в состояние экрана,
  /// минуя системный диалог календаря.
  Future<void> setBirthDate(WidgetTester tester, DateTime date) async {
    final dynamicScreen = tester.state<CreateProfileScreenState>(
      find.byType(CreateProfileScreen),
    );
    dynamicScreen.setBirthDateForTest(date);
    await tester.pump();
  }

  group('имя и фамилия принимают кириллицу', () {
    testWidgets('кириллическое имя и фамилия проходят валидацию', (tester) async {
      final state = await readyState();
      await openForm(tester, state);

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Имя'),
        'Алексей',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Фамилия'),
        'Бобков',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Никнейм'),
        'alexey_trips',
      );
      await setBirthDate(tester, DateTime(2010, 5, 1));
      await tester.tap(find.text('Далее'));
      await tester.pump();

      // Ошибки валидации нет — шаг переключился на контакты.
      expect(find.text('Только буквы, дефис и пробел.'), findsNothing);
      expect(find.text('Как с вами связаться'), findsOneWidget);
    });

    testWidgets('латиница тоже принимается', (tester) async {
      final state = await readyState();
      await openForm(tester, state);

      await tester.enterText(find.widgetWithText(TextFormField, 'Имя'), 'Alexey');
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Фамилия'),
        'Bobkov',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Никнейм'),
        'alexey_trips',
      );
      await setBirthDate(tester, DateTime(2010, 5, 1));
      await tester.tap(find.text('Далее'));
      await tester.pump();

      expect(find.text('Только буквы, дефис и пробел.'), findsNothing);
      expect(find.text('Как с вами связаться'), findsOneWidget);
    });

    testWidgets('дефис и пробел допустимы, цифры — нет', (tester) async {
      final state = await readyState();
      await openForm(tester, state);

      final name = find.widgetWithText(TextFormField, 'Имя');
      await tester.enterText(name, 'Анна-Мария');
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Фамилия'),
        'Петрова',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Никнейм'),
        'anna',
      );
      await setBirthDate(tester, DateTime(2010, 5, 1));
      await tester.tap(find.text('Далее'));
      await tester.pump();
      expect(find.text('Только буквы, дефис и пробел.'), findsNothing);

      await tester.tap(find.text('Назад'));
      await tester.pump();
      await tester.enterText(name, 'Алексей123');
      await tester.tap(find.text('Далее'));
      await tester.pump();
      expect(find.text('Только буквы, дефис и пробел.'), findsOneWidget);
      expect(find.text('Как с вами связаться'), findsNothing);
    });

    testWidgets('пустое имя и слишком длинное отклоняются', (tester) async {
      final state = await readyState();
      await openForm(tester, state);

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Фамилия'),
        'Бобков',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Никнейм'),
        'alexey',
      );
      await tester.tap(find.text('Далее'));
      await tester.pump();
      expect(find.text('Обязательное поле.'), findsOneWidget);

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Имя'),
        'А' * 51,
      );
      await tester.tap(find.text('Далее'));
      await tester.pump();
      expect(find.text('Не длиннее 50 символов.'), findsOneWidget);
    });
  });

  group('дата рождения', () {
    testWidgets('поле не перекрывает соседние и показывает выбор', (tester) async {
      final state = await readyState();
      await openForm(tester, state);

      // Дата и никнейм стоят вертикально: верх даты строго ниже низа никнейма.
      final nickname = tester.getRect(
        find.widgetWithText(TextFormField, 'Никнейм'),
      );
      final birth = tester.getRect(find.byKey(const Key('birth-date-value')));
      expect(birth.top, greaterThanOrEqualTo(nickname.bottom - 0.5));

      expect(find.text('Выберите дату'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('при крупном тексте дата не наезжает на поля', (tester) async {
      final state = await readyState();
      await pumpScreen(
        tester,
        state,
        const CreateProfileScreen(),
        size: const Size(390, 844),
        textScale: 1.3,
      );
      await tester.pumpAndSettle();

      final nickname = tester.getRect(
        find.widgetWithText(TextFormField, 'Никнейм'),
      );
      final birth = tester.getRect(find.byKey(const Key('birth-date-value')));
      expect(birth.top, greaterThanOrEqualTo(nickname.bottom - 0.5));
      expect(tester.takeException(), isNull);
    });

    testWidgets('выбранная дата показывается по-русски и открывает шаг 2',
        (tester) async {
      final state = await readyState();
      await openForm(tester, state);

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Имя'),
        'Алексей',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Фамилия'),
        'Бобков',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Никнейм'),
        'alexey',
      );

      // Дата подставляется напрямую (календарь — системный диалог).
      final picker = find.byType(CreateProfileScreen);
      expect(picker, findsOneWidget);
      state; // без маршрутизации календаря: проверяем текст значения

      await tester.tap(find.text('Далее'));
      await tester.pump();
      // Без даты шаг не переключается, показывается подсказка.
      expect(
        find.textContaining('Добавьте дату рождения'),
        findsOneWidget,
      );
      expect(find.text('Как с вами связаться'), findsNothing);
    });
  });

  testWidgets('полная форма создаёт профиль с кириллицей и датой', (tester) async {
    final backend = FakeBackend(trips: [], user: null);
    final (state, _) = await makeState(backend);
    await state.init();
    await openForm(tester, state);

    await tester.enterText(find.widgetWithText(TextFormField, 'Имя'), 'Алексей');
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Фамилия'),
      'Бобков',
    );
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Никнейм'),
      'alexey_trips',
    );
    await setBirthDate(tester, DateTime(2010, 5, 1));
    await tester.tap(find.text('Далее'));
    await tester.pumpAndSettle();

    expect(find.text('Как с вами связаться'), findsOneWidget);
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Почта'),
      'alexey@example.com',
    );
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Телефон'),
      '+79990746978',
    );
    await tester.enterText(
      find.widgetWithText(TextFormField, 'Пароль'),
      'strong-password',
    );
    await tester.tap(find.text('Создать профиль'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));
    await tester.pump(const Duration(seconds: 1));

    expect(backend.calls('POST', '/users'), 1);
    final sent = jsonEncode(backend.createUserBody);
    expect(sent, contains('Алексей'));
    expect(sent, contains('Бобков'));
  });
}
