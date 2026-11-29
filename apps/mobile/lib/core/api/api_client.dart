import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;

import '../models/models.dart';

const _configuredBaseUrl = String.fromEnvironment('API_BASE_URL');

/// Where the app looks for the TripMate backend on first launch.
///
/// Override with `--dart-define=API_BASE_URL=https://…/api/v1`. The address can
/// also be changed in Profile → Server, which is what a phone on a real network
/// needs.
String defaultApiBaseUrl() {
  if (_configuredBaseUrl.isNotEmpty) {
    return _configuredBaseUrl.replaceAll(RegExp(r'/+$'), '');
  }
  if (!kIsWeb && defaultTargetPlatform == TargetPlatform.android) {
    // The Android emulator reaches the host machine through 10.0.2.2.
    return 'http://192.168.0.105:8080/api/v1';
  }
  if (kIsWeb) {
    // A hosted build talks to its own origin, which the preview server
    // forwards to the backend; only local development uses the bare port.
    final host = Uri.base.host;
    if (host.isNotEmpty && host != 'localhost' && host != '127.0.0.1') {
      return '${Uri.base.origin}/api/v1';
    }
  }
  return 'http://localhost:8080/api/v1';
}

class ApiException implements Exception {
  ApiException(this.message, {this.statusCode, this.isNetwork = false});

  final String message;
  final int? statusCode;
  final bool isNetwork;

  @override
  String toString() => message;
}

class CreateProfileRequest {
  const CreateProfileRequest({
    required this.name,
    required this.surname,
    required this.username,
    required this.birthDate,
    required this.email,
    required this.phoneNumber,
    required this.password,
    this.description = '',
  });

  final String name;
  final String surname;
  final String username;
  final String birthDate;
  final String email;
  final String phoneNumber;
  final String password;
  final String description;

  Map<String, dynamic> toJson() => {
    'name': name,
    'surname': surname,
    'username': username,
    'description': description,
    'birth_date': birthDate,
    'email': email,
    'phone_number': phoneNumber,
    'password': password,
  };
}

class ApiClient {
  ApiClient({required String baseUrl, http.Client? httpClient})
    : _baseUrl = normalizeBaseUrl(baseUrl),
      _http = httpClient ?? http.Client();

  final http.Client _http;
  String _baseUrl;
  static const _timeout = Duration(seconds: 20);

  String get baseUrl => _baseUrl;

  set baseUrl(String value) => _baseUrl = normalizeBaseUrl(value);

  static String normalizeBaseUrl(String value) {
    var url = value.trim();
    if (url.isEmpty) return defaultApiBaseUrl();
    if (!url.startsWith('http://') && !url.startsWith('https://')) {
      url = 'http://$url';
    }
    url = url.replaceAll(RegExp(r'/+$'), '');
    if (!url.endsWith('/api/v1') && !url.contains('/api/v1/')) {
      url = '$url/api/v1';
    }
    return url;
  }

  Uri _uri(String path) => Uri.parse('$_baseUrl$path');

  Future<UserProfile> createUser(CreateProfileRequest request) async {
    final body = await _request('POST', '/users', body: request.toJson());
    return UserProfile.fromJson(_asObject(body));
  }

  Future<UserProfile> getUser(int userId) async {
    final body = await _request('GET', '/users/$userId');
    return UserProfile.fromJson(_asObject(body));
  }

  Future<List<Trip>> getTrips(int ownerId) async {
    final body = await _request('GET', '/trips/$ownerId');
    return Trip.listFromJson(body);
  }

  Future<Trip> getTrip(int ownerId, int tripId) async {
    final body = await _request('GET', '/trips/$ownerId/$tripId');
    return Trip.fromJson(_asObject(body));
  }

  Future<Trip> createTrip(int ownerId, TripDraft draft) async {
    final body = await _request(
      'POST',
      '/trips/$ownerId',
      body: draft.toJson(),
    );
    return Trip.fromJson(_asObject(body));
  }

  Future<List<RoutePlan>> getRoutes(int tripId) async {
    final body = await _request('GET', '/routes/$tripId');
    return RoutePlan.listFromJson(body);
  }

  Future<RoutePlan> generateRoute(int ownerId, int tripId) async {
    final body = await _request('POST', '/routes/$ownerId/$tripId');
    return RoutePlan.fromJson(_asObject(body));
  }

  Future<void> deleteTrip(int ownerId, int tripId) async {
    await _request('DELETE', '/trips/$ownerId/$tripId');
  }

  Future<Object?> _request(
    String method,
    String path, {
    Map<String, dynamic>? body,
  }) async {
    final request = http.Request(method, _uri(path))
      ..headers['Accept'] = 'application/json';
    if (body != null) {
      request.headers['Content-Type'] = 'application/json';
      request.body = jsonEncode(body);
    }

    http.Response response;
    try {
      response = await _http
          .send(request)
          .then(http.Response.fromStream)
          .timeout(_timeout);
    } on TimeoutException {
      throw ApiException(
        'TripMate не ответил вовремя. Проверьте соединение и повторите.',
        isNetwork: true,
      );
    } on SocketException {
      throw ApiException(
        'Не удаётся связаться с TripMate по адресу $_baseUrl. Проверьте адрес сервера в профиле.',
        isNetwork: true,
      );
    } on http.ClientException {
      throw ApiException(
        'Не удаётся связаться с TripMate по адресу $_baseUrl. Проверьте адрес сервера в профиле.',
        isNetwork: true,
      );
    }

    final decoded = _decode(response.body);
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ApiException(
        _errorMessage(decoded, response.statusCode),
        statusCode: response.statusCode,
      );
    }
    return decoded;
  }

  Object? _decode(String body) {
    if (body.trim().isEmpty) return null;
    try {
      return jsonDecode(body);
    } on FormatException {
      return body;
    }
  }

  String _errorMessage(Object? decoded, int statusCode) {
    if (decoded is Map) {
      final message = decoded['message'];
      if (message is String && message.trim().isNotEmpty) return message;
      final error = decoded['error'];
      if (error is String && error.trim().isNotEmpty) return error;
    }
    if (statusCode == 404) return 'На сервере этого нет.';
    if (statusCode == 409)
      return 'Данные изменились в другом месте. Обновите и попробуйте снова.';
    if (statusCode >= 500)
      return 'На сервере TripMate что-то сломалось. Повторите через минуту.';
    return 'Запрос отклонён (HTTP $statusCode).';
  }

  Map<String, dynamic> _asObject(Object? value) {
    if (value is Map<String, dynamic>) return value;
    if (value is Map) return value.map((k, v) => MapEntry(k.toString(), v));
    throw ApiException('TripMate sent an unexpected response.');
  }

  void close() => _http.close();
}
