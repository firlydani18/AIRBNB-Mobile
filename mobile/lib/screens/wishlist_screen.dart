import 'package:flutter/material.dart';
import '../models/property_model.dart';
import '../services/api_client.dart';
import '../widgets/property_card.dart';

class WishlistScreen extends StatefulWidget {
  const WishlistScreen({super.key});

  @override
  State<WishlistScreen> createState() => _WishlistScreenState();
}

class _WishlistScreenState extends State<WishlistScreen> {
  bool _loading = true;
  List<PropertyModel> _items = [];
  String _error = '';

  @override
  void initState() {
    super.initState();
    // Load data wishlist saat screen pertama kali dibuka.
    _load();
  }

  // _load mengambil daftar wishlist user dari API.
  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final response = await ApiClient.dio.get('/users/me/wishlist');
      final payload = response.data['data'] as Map<String, dynamic>? ?? {};
      final data = payload['items'] as List<dynamic>? ?? [];
      _items = data
          .map((e) => PropertyModel.fromJson(e as Map<String, dynamic>))
          .toList();
    } catch (e) {
      _error = e.toString();
    } finally {
      if (mounted) {
        setState(() {
          _loading = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    // RefreshIndicator memungkinkan user menarik layar untuk reload data.
    return Scaffold(
      appBar: AppBar(title: const Text('Wishlist')),
      body: RefreshIndicator(
        onRefresh: _load,
        child: _loading
            ? const Center(child: CircularProgressIndicator())
            : _error.isNotEmpty
                ? ListView(
                    children: [
                      Padding(
                        padding: const EdgeInsets.all(16),
                        child: Text(_error),
                      ),
                    ],
                  )
                : ListView(
                    padding: const EdgeInsets.all(16),
                    children: _items
                        .map((item) =>
                            PropertyCard(property: item, onTap: () {}))
                        .toList(),
                  ),
      ),
    );
  }
}
