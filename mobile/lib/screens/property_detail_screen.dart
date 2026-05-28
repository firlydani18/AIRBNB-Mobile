import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

class PropertyDetailScreen extends StatelessWidget {
  final String id;

  const PropertyDetailScreen({super.key, required this.id});

  @override
  Widget build(BuildContext context) {
    // Detail property versi starter dengan CTA menuju halaman booking.
    return Scaffold(
      appBar: AppBar(title: const Text('Property Detail')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Container(
            height: 220,
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(18),
              color: Theme.of(context).colorScheme.primaryContainer,
            ),
            child: const Center(
              child: Icon(Icons.photo_library_outlined, size: 56),
            ),
          ),
          const SizedBox(height: 16),
          Text(
            'Property #$id',
            style: Theme.of(context).textTheme.headlineSmall,
          ),
          const SizedBox(height: 8),
          Text(
            'Detail property lengkap: deskripsi, host, review, map, dan booking widget.',
            style: Theme.of(context).textTheme.bodyLarge,
          ),
          const SizedBox(height: 16),
          FilledButton(
            onPressed: () => context.push('/booking/$id'),
            child: const Text('Book Now'),
          ),
        ],
      ),
    );
  }
}
