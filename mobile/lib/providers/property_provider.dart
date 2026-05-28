import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../models/property_model.dart';
import '../repository/property_repository.dart';

final propertyRepositoryProvider = Provider<PropertyRepository>((ref) {
  return PropertyRepository();
});

final propertiesProvider = FutureProvider<List<PropertyModel>>((ref) async {
  final repo = ref.watch(propertyRepositoryProvider);
  return repo.fetchProperties();
});
