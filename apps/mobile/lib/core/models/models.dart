import 'dart:math' as math;

import '../format.dart';

/// Tolerant JSON helpers.
///
/// The backend is a Go service: a few domain structs carry no JSON tags, so the
/// same field can arrive as `id`, `ID`, `stops` or `Stops`. These helpers accept
/// both instead of depending on one casing.
String _normalizeKey(String key) => key.toLowerCase().replaceAll('_', '');

Object? _pick(Map<String, dynamic> json, String key) {
  if (json.containsKey(key)) return json[key];
  final wanted = _normalizeKey(key);
  for (final entry in json.entries) {
    if (_normalizeKey(entry.key) == wanted) return entry.value;
  }
  return null;
}

Map<String, dynamic> _asMap(Object? value) {
  if (value is Map<String, dynamic>) return value;
  if (value is Map) return value.map((k, v) => MapEntry(k.toString(), v));
  return const {};
}

String _string(Map<String, dynamic> json, String key, [String fallback = '']) {
  final value = _pick(json, key);
  if (value == null) return fallback;
  return value.toString();
}

int _int(Map<String, dynamic> json, String key, [int fallback = 0]) {
  final value = _pick(json, key);
  if (value is int) return value;
  if (value is num) return value.toInt();
  if (value is String) return int.tryParse(value) ?? fallback;
  return fallback;
}

double _double(Map<String, dynamic> json, String key, [double fallback = 0]) {
  final value = _pick(json, key);
  if (value is num) return value.toDouble();
  if (value is String) return double.tryParse(value) ?? fallback;
  return fallback;
}

List<String> _stringList(Map<String, dynamic> json, String key) {
  final value = _pick(json, key);
  if (value is! List) return const [];
  return value.map((e) => e.toString()).toList(growable: false);
}

List<Map<String, dynamic>> _mapList(Map<String, dynamic> json, String key) {
  final value = _pick(json, key);
  if (value is! List) return const [];
  return value.map(_asMap).toList(growable: false);
}

DateTime _date(Map<String, dynamic> json, String key, [DateTime? fallback]) {
  final value = _pick(json, key);
  if (value is String) {
    final parsed = DateTime.tryParse(value);
    if (parsed != null) return parsed;
  }
  return fallback ?? DateTime(1970);
}

DateTime? _dateOrNull(Object? value) {
  if (value is String) return DateTime.tryParse(value);
  return null;
}

/// Go marshals `time.Duration` as nanoseconds. Accept nanoseconds or minutes.
int durationToMinutes(Object? raw) {
  final value = raw is num ? raw.toInt() : int.tryParse('$raw') ?? 0;
  if (value <= 0) return 0;
  if (value > 10000) return Duration(microseconds: value ~/ 1000).inMinutes;
  return value;
}

class Coordinates {
  const Coordinates({required this.latitude, required this.longitude});

  final double latitude;
  final double longitude;

  factory Coordinates.fromJson(Map<String, dynamic> json) => Coordinates(
    latitude: _double(json, 'latitude'),
    longitude: _double(json, 'longitude'),
  );

  Map<String, dynamic> toJson() => {
    'latitude': latitude,
    'longitude': longitude,
  };
}

class Money {
  const Money({required this.amountMinorUnits, this.currency = 'RUB'});

  final int amountMinorUnits;
  final String currency;

  factory Money.fromJson(Map<String, dynamic> json) => Money(
    amountMinorUnits: _int(json, 'amount_minor_units'),
    currency: _string(json, 'currency', 'RUB'),
  );

  Map<String, dynamic> toJson() => {
    'amount_minor_units': amountMinorUnits,
    'currency': currency,
  };

  String get formatted => formatMoney(amountMinorUnits, currency);
}

String formatMoney(int amountMinorUnits, [String currency = 'RUB']) {
  final whole = (amountMinorUnits / 100).round();
  final symbol = currency == 'RUB' ? '₽' : currency;
  return '${formatGrouped(whole)} $symbol';
}

String formatGrouped(int value) {
  final digits = value.abs().toString();
  final buffer = StringBuffer();
  for (var i = 0; i < digits.length; i++) {
    if (i > 0 && (digits.length - i) % 3 == 0) buffer.write(' ');
    buffer.write(digits[i]);
  }
  return '${value < 0 ? '−' : ''}$buffer';
}

class DailySchedule {
  const DailySchedule({required this.startTime, required this.endTime});

  final String startTime;
  final String endTime;

  factory DailySchedule.fromJson(Map<String, dynamic> json) => DailySchedule(
    startTime: _string(json, 'start_time', '09:00'),
    endTime: _string(json, 'end_time', '21:00'),
  );

  Map<String, dynamic> toJson() => {
    'start_time': startTime,
    'end_time': endTime,
  };
}

class MealRequirement {
  const MealRequirement({
    required this.type,
    required this.start,
    required this.end,
    required this.durationMinutes,
    required this.budget,
  });

  final String type;
  final String start;
  final String end;
  final int durationMinutes;
  final Money budget;

  factory MealRequirement.fromJson(Map<String, dynamic> json) {
    final window = _asMap(_pick(json, 'window'));
    return MealRequirement(
      type: _string(json, 'meal_type', 'breakfast'),
      start: _string(window, 'start', '08:00'),
      end: _string(window, 'end', '10:00'),
      durationMinutes: durationToMinutes(_pick(json, 'duration_minutes')),
      budget: Money.fromJson(_asMap(_pick(json, 'budget'))),
    );
  }

  String get label => switch (type) {
    'breakfast' => 'Завтрак',
    'lunch' => 'Обед',
    'dinner' => 'Ужин',
    _ => type,
  };

  Map<String, dynamic> toJson() => {
    'meal_type': type,
    'window': {'start': start, 'end': end},
    'duration_minutes': durationMinutes,
    'budget': budget.toJson(),
  };
}

class Trip {
  const Trip({
    required this.id,
    required this.ownerId,
    required this.version,
    required this.name,
    required this.planningArea,
    required this.coordinates,
    required this.startDate,
    required this.endDate,
    required this.schedule,
    required this.meals,
    required this.budget,
    required this.interests,
    required this.timeZone,
    this.createdAt,
    this.updatedAt,
  });

  final int id;
  final int ownerId;
  final int version;
  final String name;
  final String planningArea;
  final Coordinates coordinates;
  final DateTime startDate;
  final DateTime endDate;
  final DailySchedule schedule;
  final List<MealRequirement> meals;
  final Money budget;
  final List<String> interests;
  final String timeZone;
  final DateTime? createdAt;
  final DateTime? updatedAt;

  factory Trip.fromJson(Map<String, dynamic> json) {
    final start = _date(json, 'start_date');
    return Trip(
      id: _int(json, 'id'),
      ownerId: _int(json, 'owner_id'),
      version: _int(json, 'version'),
      name: _string(json, 'name', 'Поездка без названия'),
      planningArea: _string(json, 'planning_area'),
      coordinates: Coordinates.fromJson(_asMap(_pick(json, 'start_location'))),
      startDate: start,
      endDate: _date(json, 'end_date', start),
      schedule: DailySchedule.fromJson(_asMap(_pick(json, 'daily_schedule'))),
      meals: _mapList(
        json,
        'meal_requirements',
      ).map(MealRequirement.fromJson).toList(growable: false),
      budget: Money.fromJson(_asMap(_pick(json, 'budget'))),
      interests: _stringList(json, 'interests'),
      timeZone: _string(json, 'time_zone', 'Europe/Moscow'),
      createdAt: _dateOrNull(_pick(json, 'created_at')),
      updatedAt: _dateOrNull(_pick(json, 'updated_at')),
    );
  }

  static List<Trip> listFromJson(Object? decoded) {
    if (decoded is! List) return const [];
    return decoded.map((e) => Trip.fromJson(_asMap(e))).toList(growable: false);
  }

  Map<String, dynamic> toJson() => {
    'id': id,
    'owner_id': ownerId,
    'version': version,
    'name': name,
    'planning_area': planningArea,
    'start_location': coordinates.toJson(),
    'start_date': formatApiDate(startDate),
    'end_date': formatApiDate(endDate),
    'daily_schedule': schedule.toJson(),
    'meal_requirements': meals.map((m) => m.toJson()).toList(growable: false),
    'budget': budget.toJson(),
    'interests': interests,
    'time_zone': timeZone,
    if (createdAt != null) 'created_at': createdAt!.toIso8601String(),
    if (updatedAt != null) 'updated_at': updatedAt!.toIso8601String(),
  };

  int get dayCount => math.max(1, _daysBetween(startDate, endDate) + 1);

  /// The line under a trip title: the city unless the title already says it,
  /// then the dates — the same words never printed twice.
  String get subtitle {
    final city = cityDisplayName(planningArea);
    final dates = formatDateRange(startDate, endDate);
    return name.toLowerCase().contains(city.toLowerCase())
        ? dates
        : '$city · $dates';
  }

  bool get isPast =>
      endDate.isBefore(DateTime.now().subtract(const Duration(days: 1)));

  bool get isActive {
    final now = DateTime.now();
    final day = DateTime(now.year, now.month, now.day);
    return !startDate.isAfter(day) && !endDate.isBefore(day);
  }

  int? get daysUntilStart {
    final now = DateTime.now();
    final today = DateTime(now.year, now.month, now.day);
    final start = DateTime(startDate.year, startDate.month, startDate.day);
    final diff = start.difference(today).inDays;
    return diff >= 0 ? diff : null;
  }
}

int _daysBetween(DateTime a, DateTime b) {
  final start = DateTime(a.year, a.month, a.day);
  final end = DateTime(b.year, b.month, b.day);
  return end.difference(start).inDays;
}

class UserProfile {
  const UserProfile({
    required this.id,
    required this.version,
    required this.name,
    required this.surname,
    required this.username,
    required this.email,
    required this.phoneNumber,
    this.description = '',
    this.birthDate = '',
  });

  final int id;
  final int version;
  final String name;
  final String surname;
  final String username;
  final String email;
  final String phoneNumber;
  final String description;
  final String birthDate;

  factory UserProfile.fromJson(Map<String, dynamic> json) => UserProfile(
    id: _int(json, 'id'),
    version: _int(json, 'version'),
    name: _string(json, 'name'),
    surname: _string(json, 'surname'),
    username: _string(json, 'username'),
    email: _string(json, 'email'),
    phoneNumber: _string(json, 'phone_number'),
    description: _string(json, 'description'),
    birthDate: _string(json, 'birth_date'),
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'version': version,
    'name': name,
    'surname': surname,
    'username': username,
    'email': email,
    'phone_number': phoneNumber,
    'description': description,
    'birth_date': birthDate,
  };

  String get fullName =>
      [name, surname].where((s) => s.trim().isNotEmpty).join(' ');

  String get initials {
    final parts = [name, surname].where((s) => s.trim().isNotEmpty).toList();
    if (parts.isEmpty) return '?';
    return parts.map((p) => p.trim().charactersFirst).join().toUpperCase();
  }
}

extension on String {
  String get charactersFirst => isEmpty ? '' : substring(0, 1);
}

class OpeningHours {
  const OpeningHours({required this.opensAt, required this.closesAt});

  /// Minutes since midnight, as stored by the backend.
  final int opensAt;
  final int closesAt;

  factory OpeningHours.fromJson(Map<String, dynamic> json) => OpeningHours(
    opensAt: _int(json, 'opens_at'),
    closesAt: _int(json, 'closes_at'),
  );

  Map<String, dynamic> toJson() => {
    'opens_at': opensAt,
    'closes_at': closesAt,
  };

  String get label {
    if (opensAt < 0 || opensAt > 1440 || closesAt < 0 || closesAt > 1440) {
      return 'Время меняется';
    }
    return '${_clock(opensAt)} – ${_clock(closesAt)}';
  }
}

String _clock(int minutes) {
  final h = (minutes ~/ 60) % 24;
  final m = minutes % 60;
  return '${h.toString().padLeft(2, '0')}:${m.toString().padLeft(2, '0')}';
}

class RouteStop {
  const RouteStop({
    required this.id,
    required this.placeId,
    required this.position,
    required this.name,
    required this.description,
    required this.categories,
    required this.interests,
    required this.address,
    required this.visitDurationMinutes,
    required this.openingHours,
    required this.coordinates,
    required this.arrival,
    required this.departure,
    this.websiteUrl,
    this.phone,
  });

  final int id;
  final int placeId;
  final int position;
  final String name;
  final String description;
  final List<String> categories;
  final List<String> interests;
  final String address;
  final String? websiteUrl;
  final String? phone;
  final int visitDurationMinutes;
  final List<OpeningHours> openingHours;
  final Coordinates coordinates;
  final DateTime? arrival;
  final DateTime? departure;

  factory RouteStop.fromJson(Map<String, dynamic> json) {
    final website = _pick(json, 'website_url');
    final phone = _pick(json, 'phone');
    return RouteStop(
      id: _int(json, 'id'),
      placeId: _int(json, 'place_id'),
      position: _int(json, 'position'),
      name: _string(json, 'name', 'Stop'),
      description: _string(json, 'description'),
      categories: _stringList(json, 'categories'),
      interests: _stringList(json, 'interests'),
      address: _string(json, 'address'),
      websiteUrl: website is String && website.isNotEmpty ? website : null,
      phone: phone is String && phone.isNotEmpty ? phone : null,
      visitDurationMinutes: _int(json, 'visit_duration_minutes'),
      openingHours: _mapList(
        json,
        'opening_hours',
      ).map(OpeningHours.fromJson).toList(growable: false),
      coordinates: Coordinates.fromJson(_asMap(_pick(json, 'coordinates'))),
      arrival: _dateOrNull(_pick(json, 'arrival_time')),
      departure: _dateOrNull(_pick(json, 'departure_time')),
    );
  }

  Map<String, dynamic> toJson() => {
    'id': id,
    'place_id': placeId,
    'position': position,
    'name': name,
    'description': description,
    'categories': categories,
    'interests': interests,
    'address': address,
    'website_url': websiteUrl,
    'phone': phone,
    'visit_duration_minutes': visitDurationMinutes,
    'opening_hours': openingHours
        .map((hours) => hours.toJson())
        .toList(growable: false),
    'coordinates': coordinates.toJson(),
    'arrival_time': arrival?.toIso8601String(),
    'departure_time': departure?.toIso8601String(),
  };
}

class RouteLeg {
  const RouteLeg({
    required this.fromStopId,
    required this.toStopId,
    required this.travelMode,
    required this.distanceMeters,
    required this.durationMinutes,
  });

  final int fromStopId;
  final int toStopId;
  final String travelMode;
  final int distanceMeters;
  final int durationMinutes;

  factory RouteLeg.fromJson(Map<String, dynamic> json) => RouteLeg(
    fromStopId: _int(json, 'from_stop_id'),
    toStopId: _int(json, 'to_stop_id'),
    travelMode: _string(json, 'travel_mode', 'walking'),
    distanceMeters: _int(json, 'distance'),
    durationMinutes: durationToMinutes(_pick(json, 'duration')),
  );

  String get label {
    final distance = distanceMeters >= 1000
        ? '${(distanceMeters / 1000).toStringAsFixed(1)} км'
        : '$distanceMeters м';
    return '${durationLabel(durationMinutes)} пешком · $distance';
  }

  Map<String, dynamic> toJson() => {
    'from_stop_id': fromStopId,
    'to_stop_id': toStopId,
    'travel_mode': travelMode,
    'distance': distanceMeters,
    'duration': durationMinutes,
  };
}

class RouteDayPlan {
  const RouteDayPlan({
    required this.id,
    required this.dayNumber,
    required this.date,
    required this.stops,
    required this.legs,
  });

  final int id;
  final int dayNumber;
  final DateTime date;
  final List<RouteStop> stops;
  final List<RouteLeg> legs;

  factory RouteDayPlan.fromJson(Map<String, dynamic> json) => RouteDayPlan(
    id: _int(json, 'id'),
    dayNumber: _int(json, 'day_number'),
    date: _date(json, 'date'),
    stops: _mapList(
      json,
      'stops',
    ).map(RouteStop.fromJson).toList(growable: false),
    legs: _mapList(json, 'legs').map(RouteLeg.fromJson).toList(growable: false),
  );

  RouteLeg? legAfter(RouteStop stop) {
    for (final leg in legs) {
      if (leg.fromStopId == stop.id) return leg;
    }
    return null;
  }

  int get totalMinutes => stops.fold(
    0,
    (sum, stop) =>
        sum +
        stop.visitDurationMinutes +
        (legAfter(stop)?.durationMinutes ?? 0),
  );

  int get totalDistanceMeters =>
      legs.fold(0, (sum, leg) => sum + leg.distanceMeters);

  Map<String, dynamic> toJson() => {
    'id': id,
    'day_number': dayNumber,
    'date': formatApiDate(date),
    'stops': stops.map((stop) => stop.toJson()).toList(growable: false),
    'legs': legs.map((leg) => leg.toJson()).toList(growable: false),
  };
}

class RoutePlan {
  const RoutePlan({
    required this.id,
    required this.tripId,
    required this.tripVersion,
    required this.version,
    required this.status,
    required this.days,
    this.createdAt,
  });

  final int id;
  final int tripId;
  final int tripVersion;
  final int version;
  final String status;
  final List<RouteDayPlan> days;
  final DateTime? createdAt;

  factory RoutePlan.fromJson(Map<String, dynamic> json) => RoutePlan(
    id: _int(json, 'id'),
    tripId: _int(json, 'trip_id'),
    tripVersion: _int(json, 'trip_version'),
    version: _int(json, 'version'),
    status: _string(json, 'status', 'generated'),
    days: _mapList(
      json,
      'days',
    ).map(RouteDayPlan.fromJson).toList(growable: false),
    createdAt: _dateOrNull(_pick(json, 'created_at')),
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'trip_id': tripId,
    'trip_version': tripVersion,
    'version': version,
    'status': status,
    'created_at': createdAt?.toIso8601String(),
    'days': days.map((day) => day.toJson()).toList(growable: false),
  };

  static List<RoutePlan> listFromJson(Object? decoded) {
    if (decoded is! List) return const [];
    return decoded
        .map((e) => RoutePlan.fromJson(_asMap(e)))
        .toList(growable: false);
  }

  int get stopCount => days.fold(0, (sum, day) => sum + day.stops.length);
}

class City {
  const City({
    required this.name,
    required this.timeZone,
    required this.latitude,
    required this.longitude,
  });

  final String name;
  final String timeZone;
  final double latitude;
  final double longitude;

  String get displayName => switch (name) {
    'Nizhny Novgorod' => 'Нижний Новгород',
    'Moscow' => 'Москва',
    'Saint Petersburg' => 'Санкт-Петербург',
    _ => name,
  };
}

/// Product configuration: the cities TripMate's planner knows about today.
const tripCities = <City>[
  City(
    name: 'Nizhny Novgorod',
    timeZone: 'Europe/Moscow',
    latitude: 56.3269,
    longitude: 44.0059,
  ),
  City(
    name: 'Moscow',
    timeZone: 'Europe/Moscow',
    latitude: 55.7558,
    longitude: 37.6173,
  ),
  City(
    name: 'Saint Petersburg',
    timeZone: 'Europe/Moscow',
    latitude: 59.9343,
    longitude: 30.3351,
  ),
];

const interestOptions = <String>['history', 'nature', 'food', 'architecture'];

String interestLabel(String value) => switch (value) {
  'history' => 'История',
  'nature' => 'Природа',
  'food' => 'Еда',
  'architecture' => 'Архитектура',
  _ => value,
};

String categoryLabel(String value) => switch (value) {
  'museum' => 'Музей',
  'art_gallery' => 'Галерея',
  'theater' => 'Театр',
  'cinema' => 'Кино',
  'monument' => 'Памятник',
  'historical_site' => 'Историческое место',
  'religious_site' => 'Храм',
  'park' => 'Парк',
  'garden' => 'Сад',
  'square' => 'Площадь',
  'street' => 'Улица',
  'architecture' => 'Архитектура',
  'observation_deck' => 'Смотровая площадка',
  'entertainment' => 'Развлечения',
  'restaurant' => 'Ресторан',
  'cafe' => 'Кафе',
  'bar' => 'Бар',
  'shopping' => 'Магазины',
  'market' => 'Рынок',
  'nature' => 'Природа',
  'zoo' => 'Зоопарк',
  'aquarium' => 'Океанариум',
  'sports' => 'Спорт',
  'event_venue' => 'Площадка',
  _ => value.replaceAll('_', ' '),
};

class TripDraft {
  TripDraft({
    required this.name,
    required this.city,
    required this.startDate,
    required this.endDate,
    required this.scheduleStart,
    required this.scheduleEnd,
    required this.meals,
    required this.budgetMinorUnits,
    required this.interests,
  });

  final String name;
  final City city;
  final DateTime startDate;
  final DateTime endDate;
  final String scheduleStart;
  final String scheduleEnd;
  final List<MealRequirement> meals;
  final int budgetMinorUnits;
  final List<String> interests;

  Map<String, dynamic> toJson() => {
    'name': name,
    'planning_area': city.name,
    'start_location': {'latitude': city.latitude, 'longitude': city.longitude},
    'start_date': formatApiDate(startDate),
    'end_date': formatApiDate(endDate),
    'daily_schedule': {'start_time': scheduleStart, 'end_time': scheduleEnd},
    'meal_requirements': meals
        .map((meal) => meal.toJson())
        .toList(growable: false),
    'budget': {'amount_minor_units': budgetMinorUnits, 'currency': 'RUB'},
    'interests': interests,
    'time_zone': city.timeZone,
  };
}

String formatApiDate(DateTime date) {
  final y = date.year.toString().padLeft(4, '0');
  final m = date.month.toString().padLeft(2, '0');
  final d = date.day.toString().padLeft(2, '0');
  return '$y-$m-$d';
}

/// Default meal windows for a first trip. Editable in the trip form.
List<MealRequirement> defaultMeals() => [
  const MealRequirement(
    type: 'breakfast',
    start: '08:00',
    end: '10:00',
    durationMinutes: 60,
    budget: Money(amountMinorUnits: 50000),
  ),
  const MealRequirement(
    type: 'lunch',
    start: '13:00',
    end: '15:00',
    durationMinutes: 90,
    budget: Money(amountMinorUnits: 120000),
  ),
  const MealRequirement(
    type: 'dinner',
    start: '19:00',
    end: '21:00',
    durationMinutes: 120,
    budget: Money(amountMinorUnits: 200000),
  ),
];
