import 'package:flutter/material.dart';
import '../services/api_client.dart';

class NotificationsScreen extends StatefulWidget {
  const NotificationsScreen({super.key});

  @override
  State<NotificationsScreen> createState() => _NotificationsScreenState();
}

class _NotificationsScreenState extends State<NotificationsScreen> {
  bool _loading = true;
  String _error = '';
  List<Map<String, dynamic>> _items = [];

  @override
  void initState() {
    super.initState();
    // Muat notifikasi pertama kali saat halaman dibuka.
    _load();
  }

  // _load mengambil list notifikasi dari API.
  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = '';
    });
    try {
      final response = await ApiClient.dio.get('/users/me/notifications');
      _items = (response.data['data'] as List<dynamic>? ?? [])
          .map((e) => e as Map<String, dynamic>)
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

  // _markRead menandai notifikasi sebagai sudah dibaca lalu refresh list.
  Future<void> _markRead(int id) async {
    await ApiClient.dio.put('/users/me/notifications/$id/read');
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    // Tampilkan state loading, error, atau list notifikasi.
    return Scaffold(
      appBar: AppBar(title: const Text('Notifications')),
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
                      final isRead = item['is_read'] == true;
                      return ListTile(
                        title: Text(item['title']?.toString() ?? '-'),
                        subtitle: Text(item['body']?.toString() ?? '-'),
                        trailing: isRead
                            ? const Icon(Icons.done, color: Colors.green)
                            : TextButton(
                                onPressed: () =>
                                    _markRead((item['id'] as num).toInt()),
                                child: const Text('Mark read'),
                              ),
                      );
                    },
                  ),
      ),
    );
  }
}
