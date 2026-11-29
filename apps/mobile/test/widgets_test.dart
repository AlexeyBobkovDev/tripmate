import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:tripmate/core/theme/theme.dart';
import 'package:tripmate/widgets/city_horizon.dart';
import 'package:tripmate/widgets/ui.dart';

Widget host(Widget child, {bool reduceMotion = false, Brightness brightness = Brightness.light}) {
  return MaterialApp(
    theme: buildAppTheme(brightness),
    home: MediaQuery(
      data: MediaQueryData(disableAnimations: reduceMotion),
      child: Scaffold(body: Center(child: child)),
    ),
  );
}

void main() {
  group('TmEyebrow', () {
    testWidgets('uppercases its label', (tester) async {
      await tester.pumpWidget(host(const TmEyebrow('Ближайшая поездка')));
      expect(find.text('БЛИЖАЙШАЯ ПОЕЗДКА'), findsOneWidget);
    });

    testWidgets('honours maxLines', (tester) async {
      await tester.pumpWidget(host(const TmEyebrow('очень длинная подпись', maxLines: 2)));
      final text = tester.widget<Text>(find.text('ОЧЕНЬ ДЛИННАЯ ПОДПИСЬ'));
      expect(text.maxLines, 2);
      expect(text.overflow, TextOverflow.ellipsis);
    });
  });

  group('TmCard', () {
    testWidgets('renders its child and reacts to taps', (tester) async {
      final semantics = tester.ensureSemantics();
      var taps = 0;
      await tester.pumpWidget(
        host(
          TmCard(
            onTap: () => taps++,
            semanticLabel: 'Карточка поездки',
            child: const Text('Внутри'),
          ),
        ),
      );
      expect(find.text('Внутри'), findsOneWidget);
      expect(
        tester.getSemantics(find.text('Внутри')).label,
        contains('Карточка поездки'),
      );
      await tester.tap(find.byType(TmCard));
      expect(taps, 1);
      semantics.dispose();
    });

    testWidgets('without onTap it is not a button', (tester) async {
      await tester.pumpWidget(host(const TmCard(child: Text('Просто'))));
      expect(find.byType(InkWell), findsNothing);
      expect(find.byType(Semantics), findsWidgets);
    });
  });

  group('TmTag', () {
    testWidgets('taps report back and selection is visible', (tester) async {
      var selected = false;
      await tester.pumpWidget(
        host(
          StatefulBuilder(
            builder: (context, setState) => TmTag(
              label: 'История',
              icon: Icons.account_balance_outlined,
              selected: selected,
              onTap: () => setState(() => selected = !selected),
            ),
          ),
        ),
      );
      expect(find.text('История'), findsOneWidget);
      await tester.tap(find.text('История'));
      await tester.pump();
      expect(selected, isTrue);
    });
  });

  group('section headers', () {
    testWidgets('TmSectionLabel shows its eyebrow and trailing widget', (tester) async {
      await tester.pumpWidget(
        host(const TmSectionLabel('Сервер', trailing: Text('Изменить'))),
      );
      expect(find.text('СЕРВЕР'), findsOneWidget);
      expect(find.text('Изменить'), findsOneWidget);
    });

    testWidgets('TmSectionTitle shows title, subtitle and trailing', (tester) async {
      await tester.pumpWidget(
        host(
          const TmSectionTitle(
            'Ваши поездки',
            subtitle: '2 поездки',
            trailing: Icon(Icons.add),
          ),
        ),
      );
      expect(find.text('Ваши поездки'), findsOneWidget);
      expect(find.text('2 поездки'), findsOneWidget);
      expect(find.byIcon(Icons.add), findsOneWidget);
    });

    testWidgets('TmSectionTitle omits a missing subtitle', (tester) async {
      await tester.pumpWidget(host(const TmSectionTitle('Заголовок')));
      expect(find.text('Заголовок'), findsOneWidget);
      expect(find.byType(Text), findsOneWidget);
    });
  });

  group('TmErrorBanner', () {
    testWidgets('shows the message and offers retry', (tester) async {
      var retries = 0;
      await tester.pumpWidget(
        host(TmErrorBanner(message: 'Нет сети', onRetry: () => retries++)),
      );
      expect(find.text('Нет сети'), findsOneWidget);
      await tester.tap(find.text('Повторить'));
      expect(retries, 1);
    });

    testWidgets('a custom retry label is used', (tester) async {
      await tester.pumpWidget(
        host(TmErrorBanner(message: 'Ошибка', retryLabel: 'Ещё раз', onRetry: () {})),
      );
      expect(find.text('Ещё раз'), findsOneWidget);
      expect(find.text('Повторить'), findsNothing);
    });

    testWidgets('without a retry callback the button disappears', (tester) async {
      await tester.pumpWidget(host(const TmErrorBanner(message: 'Только текст')));
      expect(find.byType(TextButton), findsNothing);
    });
  });

  group('TmEmptyState', () {
    testWidgets('renders title, message and action', (tester) async {
      var acted = 0;
      await tester.pumpWidget(
        host(
          TmEmptyState(
            title: 'Пока нет поездок',
            message: 'Начните с выходных',
            icon: Icons.map_outlined,
            actionLabel: 'Спланировать',
            onAction: () => acted++,
          ),
        ),
      );
      expect(find.text('Пока нет поездок'), findsOneWidget);
      expect(find.text('Начните с выходных'), findsOneWidget);
      await tester.tap(find.text('Спланировать'));
      expect(acted, 1);
    });

    testWidgets('without an action label there is no button', (tester) async {
      await tester.pumpWidget(
        host(
          const TmEmptyState(
            title: 'Пусто',
            message: 'Совсем',
            icon: Icons.inbox_outlined,
          ),
        ),
      );
      expect(find.byType(FilledButton), findsNothing);
    });
  });

  group('small pieces', () {
    testWidgets('TmAvatar shows initials at the requested size', (tester) async {
      await tester.pumpWidget(host(const TmAvatar(initials: 'АБ', size: 60)));
      expect(find.text('АБ'), findsOneWidget);
      final box = tester.widget<Container>(find.byType(Container).first);
      expect((box.constraints?.maxWidth), 60);
    });

    testWidgets('TmIconTile shows its icon', (tester) async {
      await tester.pumpWidget(host(const TmIconTile(icon: Icons.place_outlined)));
      expect(find.byIcon(Icons.place_outlined), findsOneWidget);
    });

    testWidgets('TmSpinner renders a progress indicator', (tester) async {
      await tester.pumpWidget(host(const TmSpinner()));
      expect(find.byType(CircularProgressIndicator), findsOneWidget);
    });

    testWidgets('TmDivider indents both ends', (tester) async {
      await tester.pumpWidget(host(const TmDivider(indent: 12)));
      final divider = tester.widget<Divider>(find.byType(Divider));
      expect(divider.indent, 12);
      expect(divider.endIndent, 12);
    });
  });

  group('motion', () {
    testWidgets('prefersReducedMotion reads the media query', (tester) async {
      late bool reduced;
      await tester.pumpWidget(
        host(
          Builder(
            builder: (context) {
              reduced = prefersReducedMotion(context);
              return const SizedBox();
            },
          ),
          reduceMotion: true,
        ),
      );
      expect(reduced, isTrue);
    });

    testWidgets('TmAppear fades its child in', (tester) async {
      await tester.pumpWidget(host(const TmAppear(child: Text('Привет'))));
      final opacity = tester.widget<Opacity>(
        find.descendant(of: find.byType(TmAppear), matching: find.byType(Opacity)),
      );
      expect(opacity.opacity, 0);

      await tester.pumpAndSettle();
      final settled = tester.widget<Opacity>(
        find.descendant(of: find.byType(TmAppear), matching: find.byType(Opacity)),
      );
      expect(settled.opacity, 1);
    });

    testWidgets('TmAppear drops the animation for reduced motion', (tester) async {
      await tester.pumpWidget(
        host(const TmAppear(child: Text('Привет')), reduceMotion: true),
      );
      expect(find.text('Привет'), findsOneWidget);
      expect(
        find.descendant(of: find.byType(TmAppear), matching: find.byType(Opacity)),
        findsNothing,
      );
    });

    testWidgets('TmSkeleton animates and stays still for reduced motion', (tester) async {
      await tester.pumpWidget(host(const TmSkeleton(height: 40)));
      expect(
        find.descendant(
          of: find.byType(TmSkeleton),
          matching: find.byType(AnimatedBuilder),
        ),
        findsOneWidget,
      );

      await tester.pumpWidget(
        host(const TmSkeleton(height: 40), reduceMotion: true),
      );
      expect(
        find.descendant(
          of: find.byType(TmSkeleton),
          matching: find.byType(AnimatedBuilder),
        ),
        findsNothing,
      );
    });

    testWidgets('tmPageRoute replaces the page', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: buildAppTheme(Brightness.light),
          home: Builder(
            builder: (context) => TextButton(
              onPressed: () => Navigator.of(context).push(
                tmPageRoute(const Scaffold(body: Text('Вторая страница'))),
              ),
              child: const Text('Дальше'),
            ),
          ),
        ),
      );
      await tester.tap(find.text('Дальше'));
      await tester.pumpAndSettle();
      expect(find.text('Вторая страница'), findsOneWidget);
    });
  });

  group('CityHorizon', () {
    for (final city in [
      'Nizhny Novgorod',
      'Нижний Новгород',
      'Moscow',
      'Москва',
      'Saint Petersburg',
      'СПб',
      'Kazan',
      '',
    ]) {
      testWidgets('paints "$city" without errors', (tester) async {
        await tester.pumpWidget(
          host(
            SizedBox(
              width: 300,
              height: 160,
              child: CityHorizon(city: city),
            ),
          ),
        );
        expect(find.byType(CityHorizon), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('paints in the dark theme too', (tester) async {
      await tester.pumpWidget(
        host(
          const SizedBox(
            width: 300,
            height: 160,
            child: CityHorizon(city: 'Moscow'),
          ),
          brightness: Brightness.dark,
        ),
      );
      expect(tester.takeException(), isNull);
    });

    testWidgets('skips the sun when asked', (tester) async {
      await tester.pumpWidget(
        host(
          const SizedBox(
            width: 200,
            height: 100,
            child: CityHorizon(city: 'Moscow', showSun: false),
          ),
        ),
      );
      expect(tester.takeException(), isNull);
    });

    testWidgets('survives an empty canvas', (tester) async {
      await tester.pumpWidget(
        host(const SizedBox(width: 0, height: 0, child: CityHorizon(city: 'Moscow'))),
      );
      expect(tester.takeException(), isNull);
    });
  });
}
