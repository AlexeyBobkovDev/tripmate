import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:tripmate/app_scope.dart';
import 'package:tripmate/core/api/api_client.dart';
import 'package:tripmate/core/format.dart';
import 'package:tripmate/core/models/models.dart';
import 'package:tripmate/core/session/session_store.dart';
import 'package:tripmate/core/state/app_state.dart';
import 'package:tripmate/core/theme/theme.dart';

const testBaseUrl = 'http://tripmate.test/api/v1';

Map<String, dynamic> userJson({
  int id = 1,
  String name = 'Алексей',
  String surname = 'Бобков',
  String username = 'alexey',
  String email = 'alexey@example.com',
}) => {
  'id': id,
  'version': 1,
  'name': name,
  'surname': surname,
  'username': username,
  'email': email,
  'phone_number': '+7 900 000-00-00',
  'description': 'Люблю историю',
  'birth_date': '2010-05-01',
};

Map<String, dynamic> tripJson({
  int id = 1,
  int ownerId = 1,
  String name = 'Три дня в Нижнем',
  String planningArea = 'Nizhny Novgorod',
  DateTime? startDate,
  DateTime? endDate,
  List<String> interests = const ['history', 'food'],
  int budgetMinorUnits = 1500000,
}) {
  final start = dateOnly(
    startDate ?? DateTime.now().add(const Duration(days: 10)),
  );
  final end = dateOnly(endDate ?? start.add(const Duration(days: 2)));
  return {
    'id': id,
    'owner_id': ownerId,
    'version': 1,
    'name': name,
    'planning_area': planningArea,
    'start_location': {'latitude': 56.3269, 'longitude': 44.0059},
    'start_date': formatApiDate(start),
    'end_date': formatApiDate(end),
    'daily_schedule': {'start_time': '09:00', 'end_time': '21:00'},
    'meal_requirements': [
      {
        'meal_type': 'breakfast',
        'window': {'start': '08:00', 'end': '10:00'},
        'duration_minutes': 60,
        'budget': {'amount_minor_units': 50000, 'currency': 'RUB'},
      },
    ],
    'budget': {'amount_minor_units': budgetMinorUnits, 'currency': 'RUB'},
    'interests': interests,
    'time_zone': 'Europe/Moscow',
  };
}

Map<String, dynamic> stopJson({
  int id = 1,
  int position = 1,
  String name = 'Нижегородский кремль',
  int visitMinutes = 60,
  String arrival = '2026-12-05T09:00:00+03:00',
  String departure = '2026-12-05T10:00:00+03:00',
}) => {
  'id': id,
  'place_id': id + 10,
  'position': position,
  'name': name,
  'description': 'Главная крепость города.',
  'categories': ['historical_site', 'architecture'],
  'interests': ['history'],
  'address': 'Кремль, 1',
  'visit_duration_minutes': visitMinutes,
  'opening_hours': [
    {'opens_at': 600, 'closes_at': 1080},
  ],
  'coordinates': {'latitude': 56.329, 'longitude': 44.002},
  'arrival_time': arrival,
  'departure_time': departure,
  'website_url': 'https://nn-kremlin.ru',
  'phone': '+7 831 000-00-00',
};

Map<String, dynamic> legJson({
  int fromStopId = 1,
  int toStopId = 2,
  int distanceMeters = 850,
  int durationMinutes = 12,
}) => {
  'from_stop_id': fromStopId,
  'to_stop_id': toStopId,
  'travel_mode': 'walking',
  'distance': distanceMeters,
  'duration': durationMinutes * 60 * 1000000000,
};

Map<String, dynamic> dayJson({
  int id = 1,
  int dayNumber = 1,
  String date = '2026-12-05',
  List<Map<String, dynamic>>? stops,
  List<Map<String, dynamic>>? legs,
}) => {
  'id': id,
  'day_number': dayNumber,
  'date': date,
  'stops': stops ?? [stopJson(), stopJson(id: 2, position: 2, name: 'Чкаловская лестница')],
  'legs': legs ?? [legJson()],
};

Map<String, dynamic> routeJson({
  int id = 1,
  int tripId = 1,
  int tripVersion = 1,
  List<Map<String, dynamic>>? days,
}) => {
  'id': id,
  'trip_id': tripId,
  'trip_version': tripVersion,
  'version': 1,
  'status': 'generated',
  'created_at': '2026-11-20T10:00:00Z',
  'days': days ?? [dayJson()],
};

/// In-memory stand-in for the Go API, wired through `http.testing`.
class FakeBackend {
  FakeBackend({
    List<Map<String, dynamic>>? trips,
    Map<int, List<Map<String, dynamic>>>? routes,
    this.user,
    this.tripsStatus = 200,
    this.routesStatus = 200,
    this.generateStatus = 200,
    this.deleteStatus = 204,
    this.createTripStatus = 201,
    this.offline = false,
  }) : trips = trips ?? [],
       routes = routes ?? {};

  List<Map<String, dynamic>> trips;
  Map<int, List<Map<String, dynamic>>> routes;
  Map<String, dynamic>? user;
  bool offline = false;
  int tripsStatus;
  int routesStatus;
  int generateStatus;
  int deleteStatus;
  int createTripStatus;
  int nextTripId = 101;
  int nextRouteId = 501;
  Map<String, dynamic> createUserBody = userJson();

  final List<http.Request> requests = [];

  int calls(String method, String pathSuffix) => requests
      .where((r) => r.method == method && r.url.path.endsWith(pathSuffix))
      .length;

  late final http.Client client = MockClient(_handle);

  Future<http.Response> _handle(http.Request request) async {
    requests.add(request);
    if (offline) {
      throw http.ClientException('Нет сети');
    }
    final parts = request.url.pathSegments.skip(2).toList(growable: false);

    if (parts.isNotEmpty && parts.first == 'users') {
      if (request.method == 'POST') {
        user = {...createUserBody, ...jsonDecode(request.body) as Map<String, dynamic>};
        (user as Map<String, dynamic>)['id'] = 7;
        return _json(user, 201);
      }
      if (request.method == 'GET' && parts.length == 2) {
        if (user == null) return _error(404, 'Пользователь не найден');
        return _json(user, 200);
      }
    }

    if (parts.length >= 2 && parts.first == 'trips') {
      final ownerId = int.tryParse(parts[1]) ?? 0;
      if (request.method == 'GET') {
        if (tripsStatus != 200) return _error(tripsStatus, 'Список поездок недоступен');
        return _json(trips, 200);
      }
      if (request.method == 'POST') {
        if (createTripStatus != 201) {
          return _error(createTripStatus, 'Не удалось создать поездку');
        }
        final body = jsonDecode(request.body) as Map<String, dynamic>;
        final created = {
          'id': nextTripId++,
          'owner_id': ownerId,
          'version': 1,
          'start_location': {'latitude': 56.3269, 'longitude': 44.0059},
          'time_zone': 'Europe/Moscow',
          ...body,
        };
        trips = [...trips, created];
        return _json(created, 201);
      }
      if (request.method == 'DELETE' && parts.length == 3) {
        if (deleteStatus != 204) return _error(deleteStatus, 'Не удалось удалить поездку');
        final id = int.tryParse(parts[2]);
        trips = trips.where((t) => t['id'] != id).toList(growable: false);
        return http.Response('', 204);
      }
      if (request.method == 'GET' && parts.length == 3) {
        final id = int.tryParse(parts[2]);
        final match = trips.where((t) => t['id'] == id).toList(growable: false);
        if (match.isEmpty) return _error(404, 'Поездка не найдена');
        return _json(match.first, 200);
      }
    }

    if (parts.isNotEmpty && parts.first == 'routes') {
      final tripId = int.tryParse(parts.last) ?? 0;
      if (request.method == 'GET') {
        if (routesStatus != 200) return _error(routesStatus, 'Планы недоступны');
        return _json(routes[tripId] ?? const [], 200);
      }
      if (request.method == 'POST') {
        if (generateStatus != 200) {
          return _error(generateStatus, 'Не удалось собрать план');
        }
        final plan = routeJson(id: nextRouteId++, tripId: tripId);
        routes[tripId] = [plan, ...?routes[tripId]];
        return _json(plan, 200);
      }
    }

    return _error(404, 'Неизвестный путь ${request.url.path}');
  }

  http.Response _json(Object? body, int status) => http.Response.bytes(
    utf8.encode(jsonEncode(body)),
    status,
    headers: {'content-type': 'application/json; charset=utf-8'},
  );

  http.Response _error(int status, String message) => _json({
    'error': message,
  }, status);
}

Future<(AppState, SessionStore)> makeState(
  FakeBackend backend, {
  Map<String, Object> prefs = const {},
}) async {
  SharedPreferences.setMockInitialValues(prefs);
  final store = SessionStore(await SharedPreferences.getInstance());
  final state = AppState(
    api: ApiClient(baseUrl: testBaseUrl, httpClient: backend.client),
    store: store,
  );
  return (state, store);
}

/// Prefs map that makes [AppState.init] believe a session exists.
Future<Map<String, Object>> sessionPrefs({
  Map<String, dynamic>? user,
  List<Map<String, dynamic>> trips = const [],
  Map<int, List<Map<String, dynamic>>> plans = const {},
  String baseUrl = testBaseUrl,
}) async {
  SharedPreferences.setMockInitialValues({});
  final store = SessionStore(await SharedPreferences.getInstance());
  final profile = UserProfile.fromJson(user ?? userJson());
  await store.saveSession(profile.id, profile);
  await store.saveBaseUrl(baseUrl);
  await store.saveTrips(
    Trip.listFromJson(trips),
    DateTime(2026, 11, 20, 12),
  );
  if (plans.isNotEmpty) {
    await store.savePlans(plans.map(
      (tripId, routes) => MapEntry(tripId, RoutePlan.listFromJson(routes)),
    ));
  }
  final prefs = await SharedPreferences.getInstance();
  return {
    for (final key in prefs.getKeys()) key: prefs.get(key)!,
  };
}

Future<void> pumpScreen(
  WidgetTester tester,
  AppState state,
  Widget home, {
  Size size = const Size(390, 844),
  double textScale = 1.0,
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    AppScope(
      state: state,
      child: MaterialApp(
        theme: buildAppTheme(Brightness.light),
        locale: const Locale('ru'),
        supportedLocales: const [Locale('ru')],
        localizationsDelegates: GlobalMaterialLocalizations.delegates,
        builder: (context, child) => MediaQuery(
          data: MediaQuery.of(context).copyWith(
            textScaler: TextScaler.linear(textScale),
          ),
          child: child!,
        ),
        home: home,
      ),
    ),
  );
  await tester.pump();
}
