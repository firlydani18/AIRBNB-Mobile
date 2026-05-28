import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../core/debouncer.dart';
import '../providers/property_provider.dart';
import '../shared/skeleton_list.dart';
import '../widgets/property_card.dart';

class HomeScreen extends ConsumerStatefulWidget {
  const HomeScreen({super.key});

  @override
  ConsumerState<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends ConsumerState<HomeScreen> {
  final _searchController = TextEditingController();
  final _scrollController = ScrollController();
  final _debouncer = Debouncer(delay: const Duration(milliseconds: 500));
  static const _categories = [
    'all',
    'apartment',
    'villa',
    'hotel',
    'cabin',
    'house',
  ];
  static const _sortOptions = [
    'latest',
    'cheapest',
    'highest_rating',
    'most_popular',
  ];

  @override
  void initState() {
    super.initState();
    // Deteksi posisi scroll untuk menjalankan pagination otomatis.
    _scrollController.addListener(() {
      if (_scrollController.position.pixels >=
          _scrollController.position.maxScrollExtent - 200) {
        ref.read(propertyFeedProvider.notifier).fetchMore();
      }
    });
  }

  @override
  void dispose() {
    _searchController.dispose();
    _scrollController.dispose();
    _debouncer.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final feed = ref.watch(propertyFeedProvider);
    final notifier = ref.read(propertyFeedProvider.notifier);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Discover'),
        actions: [
          IconButton(
            onPressed: () => context.push('/profile'),
            icon: const Icon(Icons.person_outline),
          ),
        ],
      ),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: RefreshIndicator(
          onRefresh: notifier.refresh,
          child: ListView(
            controller: _scrollController,
            children: [
              TextField(
                controller: _searchController,
                // Debounce agar request search tidak dipanggil setiap karakter.
                onChanged: (value) =>
                    _debouncer(() => notifier.updateQuery(value)),
                decoration: InputDecoration(
                  hintText: 'Search by location...',
                  prefixIcon: const Icon(Icons.search),
                  filled: true,
                  border: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(14),
                    borderSide: BorderSide.none,
                  ),
                ),
              ),
              const SizedBox(height: 12),
              Row(
                children: [
                  Expanded(
                    child: DropdownButtonFormField<String>(
                      initialValue:
                          feed.category.isEmpty ? 'all' : feed.category,
                      decoration: const InputDecoration(labelText: 'Category'),
                      items: _categories
                          .map(
                            (item) => DropdownMenuItem(
                              value: item,
                              child: Text(item),
                            ),
                          )
                          .toList(),
                      onChanged: (val) => notifier.updateCategory(
                        val == 'all' ? '' : (val ?? ''),
                      ),
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: DropdownButtonFormField<String>(
                      initialValue:
                          feed.sortBy.isEmpty ? 'latest' : feed.sortBy,
                      decoration: const InputDecoration(labelText: 'Sort'),
                      items: _sortOptions
                          .map(
                            (item) => DropdownMenuItem(
                              value: item,
                              child: Text(item),
                            ),
                          )
                          .toList(),
                      onChanged: (val) => notifier.updateSort(
                        val == 'latest' ? '' : (val ?? ''),
                      ),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 16),
              if (feed.items.isEmpty && feed.isLoading) const SkeletonList(),
              if (feed.items.isNotEmpty)
                ...feed.items.map(
                  (item) => PropertyCard(
                    property: item,
                    onTap: () => context.push('/property/${item.id}'),
                  ),
                ),
              if (feed.isLoading && feed.items.isNotEmpty)
                const Padding(
                  padding: EdgeInsets.symmetric(vertical: 16),
                  // Loader ini muncul saat data halaman berikutnya sedang diambil.
                  child: Center(child: CircularProgressIndicator()),
                ),
              if (!feed.hasMore && feed.items.isNotEmpty)
                const Padding(
                  padding: EdgeInsets.symmetric(vertical: 16),
                  child: Center(
                    child: Text('Semua properti sudah ditampilkan'),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
