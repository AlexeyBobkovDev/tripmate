/// A per-trip packing checklist ("Сборы").
///
/// The list lives on the device only: it is the one part of a trip the server
/// has no model for yet, and it must work on the train with no network.
class PackingItem {
  const PackingItem({required this.key, required this.label, this.done = false});

  final String key;
  final String label;
  final bool done;

  PackingItem copyWith({bool? done}) =>
      PackingItem(key: key, label: label, done: done ?? this.done);

  Map<String, dynamic> toJson() => {'k': key, 'l': label, 'd': done};

  static PackingItem? fromJson(Object? raw) {
    if (raw is! Map) return null;
    final key = raw['k']?.toString();
    final label = raw['l']?.toString();
    if (key == null || key.isEmpty || label == null || label.isEmpty) {
      return null;
    }
    return PackingItem(key: key, label: label, done: raw['d'] == true);
  }
}

/// Ten things a weekend trip actually needs. Seeded once per trip, then the
/// traveller adds, removes and ticks their own.
const defaultPackingItems = <PackingItem>[
  PackingItem(key: 'docs', label: 'Документы и билеты'),
  PackingItem(key: 'money', label: 'Карта и наличные'),
  PackingItem(key: 'charger', label: 'Зарядка и повербанк'),
  PackingItem(key: 'clothes', label: 'Одежда по погоде'),
  PackingItem(key: 'shoes', label: 'Удобная обувь'),
  PackingItem(key: 'meds', label: 'Аптечка'),
  PackingItem(key: 'umbrella', label: 'Зонт'),
  PackingItem(key: 'water', label: 'Вода и перекус'),
  PackingItem(key: 'headphones', label: 'Наушники'),
  PackingItem(key: 'camera', label: 'Камера или телефон'),
];

int packingDone(Iterable<PackingItem> items) =>
    items.where((item) => item.done).length;
