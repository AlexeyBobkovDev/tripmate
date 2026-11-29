import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:tripmate/core/api/api_client.dart';

void main() {
  late HttpServer server;
  late ApiClient api;
  final requests = <String, String?>{};

  setUpAll(() {
    // flutter_test answers every real socket request with 400; these tests
    // speak to their own loopback server instead.
    HttpOverrides.global = null;
  });

  setUp(() async {
    server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    requests.clear();
    server.listen((request) async {
      final body = await utf8.decoder.bind(request).join();
      requests['${request.method} ${request.uri.path}'] = body;
      request.response.headers.contentType = ContentType.json;
      final path = request.uri.path;

      if (path == '/api/v1/users' && request.method == 'POST') {
        request.response.statusCode = 201;
        request.response.write(
          jsonEncode({
            'id': 12,
            'version': 1,
            'name': 'Alexey',
            'surname': 'Bobkov',
            'username': 'alexey',
            'email': 'a@example.com',
            'phone_number': '+79990746978',
            'birth_date': '2008-03-01',
          }),
        );
      } else if (path == '/api/v1/trips/12' && request.method == 'GET') {
        request.response.write(
          jsonEncode([
            {
              'id': 4,
              'owner_id': 12,
              'name': 'Winter weekend',
              'planning_area': 'Nizhny Novgorod',
              'start_date': '2026-12-25',
              'end_date': '2026-12-27',
            },
          ]),
        );
      } else if (path == '/api/v1/routes/4' && request.method == 'GET') {
        request.response.write(
          jsonEncode([
            {
              'id': 8,
              'trip_id': 4,
              'status': 'generated',
              'days': [
                {
                  'id': 1,
                  'day_number': 1,
                  'date': '2026-12-25',
                  'stops': [
                    {'id': 1, 'name': 'Kremlin', 'position': 1},
                  ],
                  'legs': [],
                },
              ],
            },
          ]),
        );
      } else if (path == '/api/v1/trips/12/4' && request.method == 'GET') {
        request.response.statusCode = 404;
        request.response.write(
          jsonEncode({
            'error': 'trip not found',
            'message': 'Trip 4 does not exist',
          }),
        );
      } else {
        request.response.statusCode = 404;
        request.response.write(jsonEncode({'error': 'unknown path $path'}));
      }
      await request.response.close();
    });
    api = ApiClient(baseUrl: 'http://127.0.0.1:${server.port}');
  });

  tearDown(() async {
    api.close();
    await server.close(force: true);
  });

  test('normalises base URLs', () {
    expect(
      ApiClient.normalizeBaseUrl('example.com:8080'),
      'http://example.com:8080/api/v1',
    );
    expect(
      ApiClient.normalizeBaseUrl('https://api.example.com/api/v1/'),
      'https://api.example.com/api/v1',
    );
    expect(
      ApiClient.normalizeBaseUrl('http://localhost:3000/'),
      'http://localhost:3000/api/v1',
    );
  });

  test('creates a profile with the backend contract', () async {
    final profile = await api.createUser(
      const CreateProfileRequest(
        name: 'Alexey',
        surname: 'Bobkov',
        username: 'alexey',
        birthDate: '2008-03-01',
        email: 'a@example.com',
        phoneNumber: '+79990746978',
        password: 'supersecret',
      ),
    );

    expect(profile.id, 12);
    expect(profile.fullName, 'Alexey Bobkov');
    expect(profile.initials, 'AB');

    final sent =
        jsonDecode(requests['POST /api/v1/users']!) as Map<String, dynamic>;
    expect(sent['phone_number'], '+79990746978');
    expect(sent['birth_date'], '2008-03-01');
    expect(
      sent.keys,
      containsAll([
        'name',
        'surname',
        'username',
        'description',
        'birth_date',
        'email',
        'phone_number',
        'password',
      ]),
    );
  });

  test('lists trips and routes', () async {
    final trips = await api.getTrips(12);
    expect(trips, hasLength(1));
    expect(trips.single.dayCount, 3);

    final routes = await api.getRoutes(4);
    expect(routes.single.days.single.stops.single.name, 'Kremlin');
  });

  test('surfaces the server message on an error', () async {
    expect(
      () => api.getTrip(12, 4),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 404)
            .having((e) => e.message, 'message', 'Trip 4 does not exist'),
      ),
    );
  });

  test('marks connection failures as network errors', () async {
    final closed = await ServerSocket.bind(InternetAddress.loopbackIPv4, 0);
    final port = closed.port;
    await closed.close();
    final offline = ApiClient(baseUrl: 'http://127.0.0.1:$port');

    await expectLater(
      offline.getTrips(1),
      throwsA(
        isA<ApiException>().having((e) => e.isNetwork, 'isNetwork', isTrue),
      ),
    );
    offline.close();
  });
}
