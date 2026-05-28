import 'package:flutter/material.dart';
import '../services/api_client.dart';

class BookingHistoryScreen extends StatefulWidget {
  const BookingHistoryScreen({super.key});

  @override
  State<BookingHistoryScreen> createState() => _BookingHistoryScreenState();
}

class _BookingHistoryScreenState extends State<BookingHistoryScreen> {
  bool _loading = true;
  String _error = '';
  List<Map<String, dynamic>> _items = [];

  @override
  void initState() {
    super.initState();
    // Muat riwayat booking saat screen pertama dibuka.
    _load();
  }

  // _load mengambil data booking milik user login.
  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final response = await ApiClient.dio.get('/bookings');
      final list = (response.data['data'] as List<dynamic>? ?? [])
          .map((e) => e as Map<String, dynamic>)
          .toList();
      _items = list;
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
    // Menampilkan daftar booking beserta status dan total pembayaran.
    return Scaffold(
      appBar: AppBar(title: const Text('Booking History')),
      body: RefreshIndicator(
        onRefresh: _load,
        child: _loading
            ? const Center(child: CircularProgressIndicator())
            : _error.isNotEmpty
                ? ListView(children: [
                    Padding(
                        padding: const EdgeInsets.all(16), child: Text(_error))
                  ])
                : ListView.builder(
                    itemCount: _items.length,
                    itemBuilder: (context, index) {
                      final item = _items[index];
                      final property =
                          item['property'] as Map<String, dynamic>? ?? {};
                      return Card(
                        margin: const EdgeInsets.symmetric(
                            horizontal: 16, vertical: 6),
                        child: ListTile(
                          title: Text(property['title']?.toString() ??
                              'Property #${item['property_id']}'),
                          subtitle: Text(
                            '${item['check_in_date']} - ${item['check_out_date']} • ${item['status']}',
                          ),
                          trailing: Text('Rp${item['total_amount']}'),
                        ),
                      );
                    },
                  ),
      ),
    );
  }
}
