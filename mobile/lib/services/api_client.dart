import 'package:dio/dio.dart';
import 'package:hive_flutter/hive_flutter.dart';
import '../config/app_config.dart';

class ApiClient {
  ApiClient._();

  static final Dio dio = _create();

  static Dio _create() {
    // Base client untuk semua request API.
    final client = Dio(
      BaseOptions(
        baseUrl: AppConfig.baseUrl,
        connectTimeout: const Duration(seconds: 20),
        receiveTimeout: const Duration(seconds: 20),
        headers: {'Content-Type': 'application/json'},
      ),
    );
    client.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          // Ambil access token dari Hive dan inject ke header Authorization.
          final box = Hive.box('app_box');
          final token = box.get('access_token') as String?;
          if (token != null && token.isNotEmpty) {
            options.headers['Authorization'] = 'Bearer $token';
          }
          handler.next(options);
        },
      ),
    );
    return client;
  }
}
