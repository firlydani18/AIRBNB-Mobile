import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../providers/property_provider.dart';
import '../shared/skeleton_list.dart';
import '../widgets/property_card.dart';

class HomeScreen extends ConsumerWidget {
  const HomeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final properties = ref.watch(propertiesProvider);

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
        child: properties.when(
          data: (items) => RefreshIndicator(
            onRefresh: () async => ref.refresh(propertiesProvider.future),
            child: ListView(
              children: [
                TextField(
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
                const SizedBox(height: 16),
                for (final item in items)
                  PropertyCard(
                    property: item,
                    onTap: () => context.push('/property/${item.id}'),
                  ),
              ],
            ),
          ),
          loading: () => const SkeletonList(),
          error: (error, _) => Center(child: Text(error.toString())),
        ),
      ),
    );
  }
}
