import '../models/property_model.dart';
import '../services/api_client.dart';

class PropertyRepository {
  // fetchProperties mengambil listing property dengan query dinamis.
  Future<List<PropertyModel>> fetchProperties({
    String? location,
    String? category,
    String? sortBy,
    int offset = 0,
    int limit = 20,
  }) async {
    final query = <String, dynamic>{'offset': offset, 'limit': limit};
    if (location != null && location.trim().isNotEmpty) {
      query['location'] = location.trim();
    }
    if (category != null && category.trim().isNotEmpty) {
      query['category'] = category.trim();
    }
    if (sortBy != null && sortBy.trim().isNotEmpty) {
      query['sort_by'] = sortBy.trim();
    }

    final response = await ApiClient.dio.get(
      '/properties',
      queryParameters: query,
    );
    final data = response.data['data'] as List<dynamic>? ?? [];
    return data
        .map((item) => PropertyModel.fromJson(item as Map<String, dynamic>))
        .toList();
  }
}
