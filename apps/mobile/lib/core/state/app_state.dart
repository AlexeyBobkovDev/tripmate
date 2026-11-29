// ignore_for_file: prefer_initializing_formals
import 'package:flutter/foundation.dart';

import '../api/api_client.dart';
import '../models/models.dart';
import '../session/packing.dart';
import '../session/session_store.dart';

enum RouteLoadStatus { idle, loading, ready, error }

class RouteLoad {
  const RouteLoad({
    this.status = RouteLoadStatus.idle,
    this.plans = const [],
    this.error,
    this.cached = false,
  });

  final RouteLoadStatus status;
  final List<RoutePlan> plans;
  final String? error;

  /// True when the plans come from the on-device cache and have not been
  /// confirmed by the server in this session yet.
  final bool cached;

  RoutePlan? get latest => plans.isEmpty ? null : plans.first;
}

class AppState extends ChangeNotifier {
  AppState({required ApiClient api, required SessionStore store})
    : _api = api,
      _store = store;

  final ApiClient _api;
  final SessionStore _store;

  UserProfile? _user;
  List<Trip> _trips = const [];
  bool _initializing = true;
  bool _tripsLoading = false;
  String? _tripsError;
  bool _offline = false;
  DateTime? _lastSynced;
  final Map<int, RouteLoad> _routes = {};
  final Map<int, List<PackingItem>> _packing = {};

  UserProfile? get user => _user;
  List<Trip> get trips => _trips;
  bool get initializing => _initializing;
  bool get tripsLoading => _tripsLoading;
  String? get tripsError => _tripsError;
  bool get offline => _offline;
  DateTime? get lastSynced => _lastSynced;
  String get baseUrl => _api.baseUrl;
  bool get hasSession => _user != null;

  RouteLoad routeState(int tripId) => _routes[tripId] ?? const RouteLoad();

  /// The packing list of a trip: the traveller's own once they touched it,
  /// otherwise the ten things a weekend trip needs.
  List<PackingItem> packingFor(int tripId) =>
      _packing[tripId] ?? defaultPackingItems;

  int packingDoneFor(int tripId) => packingDone(packingFor(tripId));

  Future<void> togglePackingItem(int tripId, String key) async {
    final items = [...packingFor(tripId)];
    final index = items.indexWhere((item) => item.key == key);
    if (index < 0) return;
    items[index] = items[index].copyWith(done: !items[index].done);
    _packing[tripId] = items;
    notifyListeners();
    await _store.savePacking(_packing);
  }

  Future<void> addPackingItem(int tripId, String label) async {
    final text = label.trim();
    if (text.isEmpty || text.length > 60) return;
    final items = [...packingFor(tripId)];
    final exists = items.any(
      (item) => item.label.toLowerCase() == text.toLowerCase(),
    );
    if (exists) return;
    items.add(
      PackingItem(
        key: 'own-${DateTime.now().microsecondsSinceEpoch}',
        label: text,
      ),
    );
    _packing[tripId] = items;
    notifyListeners();
    await _store.savePacking(_packing);
  }

  Future<void> removePackingItem(int tripId, String key) async {
    final items = packingFor(
      tripId,
    ).where((item) => item.key != key).toList(growable: false);
    _packing[tripId] = items;
    notifyListeners();
    await _store.savePacking(_packing);
  }

  /// Back to the ten defaults, all unticked.
  Future<void> resetPacking(int tripId) async {
    _packing.remove(tripId);
    notifyListeners();
    await _store.savePacking(_packing);
  }

  Future<void> init() async {
    final snapshot = _store.load();
    if (snapshot.baseUrl.isNotEmpty) {
      _api.baseUrl = snapshot.baseUrl;
    }
    for (final entry in snapshot.plans.entries) {
      _routes[entry.key] = RouteLoad(plans: entry.value, cached: true);
    }
    _packing.addAll(_store.loadPacking());
    if (snapshot.user != null) {
      _user = snapshot.user;
      _trips = snapshot.trips;
      _lastSynced = snapshot.syncedAt;
      _initializing = false;
      notifyListeners();
      await refreshTrips();
      return;
    }
    _initializing = false;
    notifyListeners();
  }

  Future<void> createProfile(CreateProfileRequest request) async {
    final profile = await _api.createUser(request);
    _user = profile;
    _offline = false;
    await _store.saveSession(profile.id, profile);
    notifyListeners();
    await refreshTrips();
  }

  Future<void> connectExistingProfile(int userId) async {
    final profile = await _api.getUser(userId);
    _user = profile;
    _offline = false;
    await _store.saveSession(profile.id, profile);
    notifyListeners();
    await refreshTrips();
  }

  Future<void> refreshTrips() async {
    final profile = _user;
    if (profile == null) return;
    _tripsLoading = true;
    _tripsError = null;
    notifyListeners();
    try {
      final trips = await _api.getTrips(profile.id);
      _trips = _sortTrips(trips);
      _offline = false;
      _lastSynced = DateTime.now();
      await _store.saveTrips(_trips, _lastSynced!);
    } on ApiException catch (error) {
      _offline = error.isNetwork;
      _tripsError = error.message;
    } catch (error) {
      _tripsError = 'Не удалось загрузить поездки.';
      debugPrint('refreshTrips: $error');
    } finally {
      _tripsLoading = false;
      notifyListeners();
    }
  }

  Future<Trip> createTrip(TripDraft draft) async {
    final profile = _user;
    if (profile == null) {
      throw ApiException('Сначала создайте профиль, потом планируйте поездку.');
    }
    final trip = await _api.createTrip(profile.id, draft);
    _trips = _sortTrips([trip, ..._trips.where((t) => t.id != trip.id)]);
    _offline = false;
    _lastSynced = DateTime.now();
    await _store.saveTrips(_trips, _lastSynced!);
    notifyListeners();
    return trip;
  }

  Future<void> deleteTrip(Trip trip) async {
    final profile = _user;
    if (profile == null) return;
    await _api.deleteTrip(profile.id, trip.id);
    _trips = _trips.where((t) => t.id != trip.id).toList(growable: false);
    _routes.remove(trip.id);
    _packing.remove(trip.id);
    await _persistPlans();
    await _store.savePacking(_packing);
    await _store.saveTrips(_trips, _lastSynced ?? DateTime.now());
    notifyListeners();
  }

  Future<void> loadRoutes(int tripId, {bool force = false}) async {
    final current = routeState(tripId);
    if (!force &&
        current.status == RouteLoadStatus.ready &&
        !current.cached) {
      return;
    }
    if (current.status == RouteLoadStatus.loading) return;
    _routes[tripId] = RouteLoad(
      status: RouteLoadStatus.loading,
      plans: current.plans,
      cached: current.cached,
    );
    notifyListeners();
    try {
      final plans = await _api.getRoutes(tripId);
      _routes[tripId] = RouteLoad(
        status: RouteLoadStatus.ready,
        plans: _trimPlans(plans),
      );
      await _persistPlans();
    } on ApiException catch (error) {
      _routes[tripId] = RouteLoad(
        status: RouteLoadStatus.error,
        plans: current.plans,
        error: error.message,
        cached: current.cached,
      );
    } finally {
      notifyListeners();
    }
  }

  Future<RoutePlan?> generateRoute(Trip trip) async {
    final profile = _user;
    if (profile == null) return null;
    _routes[trip.id] = RouteLoad(
      status: RouteLoadStatus.loading,
      plans: routeState(trip.id).plans,
    );
    notifyListeners();
    try {
      final plan = await _api.generateRoute(profile.id, trip.id);
      _routes[trip.id] = RouteLoad(
        status: RouteLoadStatus.ready,
        plans: _trimPlans([
          plan,
          ...routeState(trip.id).plans.where((p) => p.id != plan.id),
        ]),
      );
      await _persistPlans();
      notifyListeners();
      return plan;
    } on ApiException catch (error) {
      _routes[trip.id] = RouteLoad(
        status: RouteLoadStatus.error,
        plans: routeState(trip.id).plans,
        error: error.message,
      );
      notifyListeners();
      rethrow;
    }
  }

  Future<void> updateBaseUrl(String value) async {
    final normalized = ApiClient.normalizeBaseUrl(value);
    _api.baseUrl = normalized;
    await _store.saveBaseUrl(normalized);
    _routes.clear();
    await _store.savePlans(const {});
    notifyListeners();
    if (_user != null) {
      await refreshTrips();
    }
  }

  Future<void> signOut() async {
    await _store.clearSession();
    _user = null;
    _trips = const [];
    _routes.clear();
    _packing.clear();
    _tripsError = null;
    _offline = false;
    _lastSynced = null;
    notifyListeners();
  }

  Future<void> _persistPlans() => _store.savePlans({
    for (final entry in _routes.entries)
      if (entry.value.plans.isNotEmpty)
        entry.key: _trimPlans(entry.value.plans),
  });

  /// A trip keeps the three newest plans; older ones are only seen by the
  /// cache and the heap, and rebuilding a route is one tap away.
  static const planHistoryLimit = 3;

  List<RoutePlan> _trimPlans(List<RoutePlan> plans) => plans.length <= planHistoryLimit
      ? plans
      : plans.sublist(0, planHistoryLimit);

  List<Trip> _sortTrips(List<Trip> trips) {
    final list = [...trips];
    list.sort((a, b) {
      if (a.isPast != b.isPast) return a.isPast ? 1 : -1;
      return a.startDate.compareTo(b.startDate);
    });
    return List.unmodifiable(list);
  }
}
