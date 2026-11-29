import 'dart:convert';

import 'package:shared_preferences/shared_preferences.dart';

import '../models/models.dart';
import 'packing.dart';

class SessionSnapshot {
  const SessionSnapshot({
    required this.baseUrl,
    this.user,
    this.trips = const [],
    this.syncedAt,
    this.plans = const {},
  });

  final String baseUrl;
  final UserProfile? user;
  final List<Trip> trips;
  final DateTime? syncedAt;

  /// The latest route plans per trip, so a trip opens with its plan even
  /// while the server is unreachable.
  final Map<int, List<RoutePlan>> plans;
}

/// Everything the app remembers between launches: the chosen server, the
/// profile id and a last-known copy of the trips so the list opens offline.
class SessionStore {
  SessionStore(this._prefs);

  static const _kUserId = 'tripmate.user_id';
  static const _kBaseUrl = 'tripmate.base_url';
  static const _kUser = 'tripmate.user';
  static const _kTrips = 'tripmate.trips';
  static const _kSyncedAt = 'tripmate.synced_at';
  static const _kPlans = 'tripmate.plans';
  static const _kPacking = 'tripmate.packing';

  final SharedPreferences _prefs;

  SessionSnapshot load() {
    final userRaw = _prefs.getString(_kUser);
    UserProfile? user;
    if (userRaw != null) {
      try {
        user = UserProfile.fromJson(
          (jsonDecode(userRaw) as Map).map((k, v) => MapEntry(k.toString(), v)),
        );
      } catch (_) {
        user = null;
      }
    }

    final tripsRaw = _prefs.getString(_kTrips);
    List<Trip> trips = const [];
    if (tripsRaw != null) {
      try {
        trips = Trip.listFromJson(jsonDecode(tripsRaw));
      } catch (_) {
        trips = const [];
      }
    }

    var plans = const <int, List<RoutePlan>>{};
    final plansRaw = _prefs.getString(_kPlans);
    if (plansRaw != null) {
      try {
        final decoded = jsonDecode(plansRaw);
        final parsed = <int, List<RoutePlan>>{};
        if (decoded is Map) {
          for (final entry in decoded.entries) {
            final id = int.tryParse('${entry.key}');
            final list = RoutePlan.listFromJson(entry.value);
            if (id != null && list.isNotEmpty) parsed[id] = list;
          }
        }
        plans = Map.unmodifiable(parsed);
      } catch (_) {
        plans = const {};
      }
    }

    final synced = _prefs.getString(_kSyncedAt);
    return SessionSnapshot(
      baseUrl: _prefs.getString(_kBaseUrl) ?? '',
      user: user,
      trips: trips,
      syncedAt: synced == null ? null : DateTime.tryParse(synced),
      plans: plans,
    );
  }

  Future<void> saveSession(int userId, UserProfile user) async {
    await _prefs.setInt(_kUserId, userId);
    await _prefs.setString(_kUser, jsonEncode(user.toJson()));
  }

  Future<void> saveUser(UserProfile user) async {
    await _prefs.setInt(_kUserId, user.id);
    await _prefs.setString(_kUser, jsonEncode(user.toJson()));
  }

  Future<void> saveTrips(List<Trip> trips, DateTime syncedAt) async {
    await _prefs.setString(
      _kTrips,
      jsonEncode(trips.map((trip) => trip.toJson()).toList(growable: false)),
    );
    await _prefs.setString(_kSyncedAt, syncedAt.toIso8601String());
  }

  Future<void> saveBaseUrl(String baseUrl) =>
      _prefs.setString(_kBaseUrl, baseUrl);

  Future<void> savePlans(Map<int, List<RoutePlan>> plans) async {
    final present = {
      for (final entry in plans.entries)
        if (entry.value.isNotEmpty) '${entry.key}': entry.value,
    };
    if (present.isEmpty) {
      await _prefs.remove(_kPlans);
      return;
    }
    await _prefs.setString(
      _kPlans,
      jsonEncode({
        for (final entry in present.entries)
          entry.key: entry.value
              .map((plan) => plan.toJson())
              .toList(growable: false),
      }),
    );
  }

  Map<int, List<PackingItem>> loadPacking() {
    final raw = _prefs.getString(_kPacking);
    if (raw == null) return const {};
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! Map) return const {};
      final parsed = <int, List<PackingItem>>{};
      for (final entry in decoded.entries) {
        final id = int.tryParse('${entry.key}');
        final list = entry.value;
        if (id == null || list is! List) continue;
        final items = list
            .map(PackingItem.fromJson)
            .whereType<PackingItem>()
            .toList(growable: false);
        if (items.isNotEmpty) parsed[id] = List.unmodifiable(items);
      }
      return parsed;
    } catch (_) {
      return const {};
    }
  }

  Future<void> savePacking(Map<int, List<PackingItem>> packing) async {
    if (packing.isEmpty) {
      await _prefs.remove(_kPacking);
      return;
    }
    await _prefs.setString(
      _kPacking,
      jsonEncode({
        for (final entry in packing.entries)
          '${entry.key}': entry.value
              .map((item) => item.toJson())
              .toList(growable: false),
      }),
    );
  }

  Future<void> clearSession() async {
    await _prefs.remove(_kUserId);
    await _prefs.remove(_kUser);
    await _prefs.remove(_kTrips);
    await _prefs.remove(_kSyncedAt);
    await _prefs.remove(_kPlans);
    await _prefs.remove(_kPacking);
  }
}
