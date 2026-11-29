import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:tripmate/core/format.dart';
import 'package:tripmate/core/session/packing.dart';
import 'package:tripmate/core/session/session_store.dart';
import 'package:tripmate/core/state/app_state.dart';
import 'package:tripmate/features/trip_detail/packing_sheet.dart';
import 'package:tripmate/features/trips/trips_screen.dart';

import 'support/fixtures.dart';

Future<({AppState state, SessionStore store})> _bundle({
  Map<String, dynamic>? trip,
}) async {
  final json = trip ?? tripJson(id: 1);
  final backend = FakeBackend(
    trips: [json],
    routes: {
      1: [routeJson(id: 1)],
    },
    user: userJson(),
  );
  final (state, store) = await makeState(
    backend,
    prefs: await sessionPrefs(trips: [json]),
  );
  await state.init();
  return (state: state, store: store);
}

void main() {
  group('список вещей', () {
    test('по умолчанию — десять вещей с уникальными ключами', () {
      expect(defaultPackingItems, hasLength(10));
      expect(
        defaultPackingItems.map((i) => i.key).toSet(),
        hasLength(defaultPackingItems.length),
      );
      expect(defaultPackingItems.every((i) => i.label.isNotEmpty), isTrue);
    });

    test('счётчик считает только отмеченные', () {
      final items = [
        const PackingItem(key: 'a', label: 'А', done: true),
        const PackingItem(key: 'b', label: 'Б'),
      ];
      expect(packingDone(items), 1);
      expect(packingDone(const <PackingItem>[]), 0);
    });

    test('json переживает круговой обход и отбрасывает мусор', () {
      const item = PackingItem(key: 'docs', label: 'Документы', done: true);
      final back = PackingItem.fromJson(item.toJson())!;
      expect(back.key, 'docs');
      expect(back.label, 'Документы');
      expect(back.done, isTrue);
      expect(PackingItem.fromJson(null), isNull);
      expect(PackingItem.fromJson({'k': ''}), isNull);
      expect(PackingItem.fromJson('нет'), isNull);
    });
  });

  group('хранилище', () {
    test('сохраняет и читает список по поездке', () async {
      SharedPreferences.setMockInitialValues({});
      final store = SessionStore(await SharedPreferences.getInstance());
      await store.savePacking({
        7: const [
          PackingItem(key: 'docs', label: 'Документы', done: true),
          PackingItem(key: 'ternos', label: 'Термос'),
        ],
      });
      final loaded = store.loadPacking();
      expect(loaded.keys, [7]);
      expect(loaded[7], hasLength(2));
      expect(loaded[7]!.first.done, isTrue);
    });

    test('битый json не роняет приложение', () async {
      SharedPreferences.setMockInitialValues({'tripmate.packing': '{oops'});
      final store = SessionStore(await SharedPreferences.getInstance());
      expect(store.loadPacking(), isEmpty);
    });

    test('пустой список стирает ключ', () async {
      SharedPreferences.setMockInitialValues({});
      final store = SessionStore(await SharedPreferences.getInstance());
      await store.savePacking({
        1: const [PackingItem(key: 'a', label: 'А')],
      });
      await store.savePacking({});
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.containsKey('tripmate.packing'), isFalse);
    });
  });

  group('состояние приложения', () {
    test('отметка сохраняется и видна новому запуску', () async {
      final b = await _bundle();
      expect(b.state.packingFor(1), hasLength(10));
      expect(b.state.packingDoneFor(1), 0);

      await b.state.togglePackingItem(1, 'docs');
      expect(b.state.packingDoneFor(1), 1);
      expect(b.store.loadPacking()[1]!.first.done, isTrue);

      final prefs = await SharedPreferences.getInstance();
      final saved = {for (final key in prefs.getKeys()) key: prefs.get(key)!};
      final (state2, _) = await makeState(
        FakeBackend(trips: [tripJson(id: 1)], routes: {}),
        prefs: saved,
      );
      await state2.init();
      expect(state2.packingDoneFor(1), 1);
    });

    test('своя вещь добавляется, дубль и пустое — нет', () async {
      final b = await _bundle();
      await b.state.addPackingItem(1, '  Термос ');
      final items = b.state.packingFor(1);
      expect(items, hasLength(11));
      expect(items.last.label, 'Термос');

      await b.state.addPackingItem(1, 'термос');
      expect(b.state.packingFor(1), hasLength(11));

      await b.state.addPackingItem(1, '   ');
      expect(b.state.packingFor(1), hasLength(11));

      await b.state.addPackingItem(1, 'x' * 61);
      expect(b.state.packingFor(1), hasLength(11));
    });

    test('вещь удаляется, список сбрасывается', () async {
      final b = await _bundle();
      await b.state.togglePackingItem(1, 'docs');
      final key = b.state.packingFor(1).first.key;
      await b.state.removePackingItem(1, key);
      expect(b.state.packingFor(1).map((i) => i.key), isNot(contains(key)));

      await b.state.resetPacking(1);
      expect(b.state.packingFor(1), hasLength(10));
      expect(b.state.packingDoneFor(1), 0);
      expect(b.store.loadPacking(), isEmpty);
    });
  });

  group('экран сборов', () {
    testWidgets('карточка показывает прогресс и открывает список', (
      tester,
    ) async {
      final b = await _bundle();
      await pumpScreen(
        tester,
        b.state,
        PackingSheet(trip: b.state.trips.first),
      );
      await tester.pumpAndSettle();
      expect(find.text('0 из 10 готово'), findsOneWidget);
      expect(find.text('Документы и билеты'), findsOneWidget);

      await tester.tap(find.text('Документы и билеты'));
      await tester.pumpAndSettle();
      expect(find.text('1 из 10 готово'), findsOneWidget);
      expect(b.state.packingDoneFor(1), 1);
    });

    testWidgets('своя вещь через поле ввода', (tester) async {
      final b = await _bundle();
      await pumpScreen(
        tester,
        b.state,
        PackingSheet(trip: b.state.trips.first),
      );
      await tester.pumpAndSettle();
      final addButton = find.byTooltip('Добавить в список');
      await tester.scrollUntilVisible(
        addButton,
        200,
        scrollable: find.byType(Scrollable).last,
      );
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextField), 'Термос');
      await tester.tap(addButton);
      await tester.pumpAndSettle();
      expect(b.state.packingFor(1).last.label, 'Термос');
      expect(find.text('Термос'), findsWidgets);
    });

    testWidgets('главный экран зовёт собраться перед близкой поездкой', (
      tester,
    ) async {
      final soon = tripJson(
        id: 1,
        startDate: dateOnly(DateTime.now().add(const Duration(days: 3))),
      );
      final b = await _bundle(trip: soon);
      await pumpScreen(
        tester,
        b.state,
        TripsScreen(onCreateTrip: () {}, onOpenProfile: () {}),
      );
      await tester.pumpAndSettle();
      expect(find.text('Сборы: 0 из 10'), findsOneWidget);

      await tester.tap(find.text('Сборы: 0 из 10'));
      await tester.pumpAndSettle();
      expect(find.text('0 из 10 готово'), findsOneWidget);
    });
  });
}
