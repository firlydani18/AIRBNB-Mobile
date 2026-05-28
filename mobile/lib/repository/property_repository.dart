import '../models/property_model.dart';
import '../services/api_client.dart';

class PropertyRepository {
  Future<List<PropertyModel>> fetchProperties({String? location, int offset = 0}) async {
    final response = await ApiClient.dio.get(
      '/properties',
      queryParameters: {
        'location': location,
        'offset': offset,
        'limit': 20,
      },
    );
    final data = response.data['data'] as List<dynamic>? ?? [];
    return data.map((item) => PropertyModel.fromJson(item as Map<String, dynamic>)).toList();
  }
}
