import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../models/property_model.dart';
import '../repository/property_repository.dart';

final propertyRepositoryProvider = Provider<PropertyRepository>((ref) {
  return PropertyRepository();
});

class PropertyFeedState {
  final List<PropertyModel> items;
  final bool isLoading;
  final bool hasMore;
  final int offset;
  final String query;
  final String category;
  final String sortBy;

  const PropertyFeedState({
    this.items = const [],
    this.isLoading = false,
    this.hasMore = true,
    this.offset = 0,
    this.query = '',
    this.category = '',
    this.sortBy = '',
  });

  PropertyFeedState copyWith({
    List<PropertyModel>? items,
    bool? isLoading,
    bool? hasMore,
    int? offset,
    String? query,
    String? category,
    String? sortBy,
  }) {
    return PropertyFeedState(
      items: items ?? this.items,
      isLoading: isLoading ?? this.isLoading,
      hasMore: hasMore ?? this.hasMore,
      offset: offset ?? this.offset,
      query: query ?? this.query,
      category: category ?? this.category,
      sortBy: sortBy ?? this.sortBy,
    );
  }
}

class PropertyFeedNotifier extends StateNotifier<PropertyFeedState> {
  PropertyFeedNotifier(this._repo) : super(const PropertyFeedState()) {
    initialLoad();
  }

  final PropertyRepository _repo;
  static const int _pageSize = 10;

  Future<void> initialLoad() async {
    // First load hanya dijalankan sekali saat notifier dibuat.
    if (state.items.isNotEmpty || state.isLoading) return;
    await refresh();
  }

  Future<void> refresh() async {
    // Reset list + pagination, lalu muat data dari halaman pertama.
    state = state.copyWith(
      isLoading: true,
      hasMore: true,
      offset: 0,
      items: [],
    );
    try {
      final items = await _repo.fetchProperties(
        location: state.query,
        category: state.category,
        sortBy: state.sortBy,
        offset: 0,
        limit: _pageSize,
      );
      state = state.copyWith(
        items: items,
        isLoading: false,
        hasMore: items.length >= _pageSize,
        offset: items.length,
      );
    } catch (_) {
      state = state.copyWith(isLoading: false, hasMore: false);
    }
  }

  Future<void> fetchMore() async {
    // Infinite scroll: ambil data lanjutan berdasarkan offset saat ini.
    if (state.isLoading || !state.hasMore) return;
    state = state.copyWith(isLoading: true);
    try {
      final next = await _repo.fetchProperties(
        location: state.query,
        category: state.category,
        sortBy: state.sortBy,
        offset: state.offset,
        limit: _pageSize,
      );
      state = state.copyWith(
        items: [...state.items, ...next],
        isLoading: false,
        hasMore: next.length >= _pageSize,
        offset: state.offset + next.length,
      );
    } catch (_) {
      state = state.copyWith(isLoading: false);
    }
  }

  Future<void> updateQuery(String value) async {
    // Set query baru lalu reload data agar hasil search terbarui.
    state = state.copyWith(query: value);
    await refresh();
  }

  Future<void> updateCategory(String value) async {
    state = state.copyWith(category: value);
    await refresh();
  }

  Future<void> updateSort(String value) async {
    state = state.copyWith(sortBy: value);
    await refresh();
  }
}

final propertyFeedProvider =
    StateNotifierProvider<PropertyFeedNotifier, PropertyFeedState>((ref) {
  final repo = ref.watch(propertyRepositoryProvider);
  return PropertyFeedNotifier(repo);
});
