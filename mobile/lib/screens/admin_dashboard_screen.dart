import 'dart:async';

import 'package:flutter/material.dart';
import '../services/api_client.dart';

class AdminDashboardScreen extends StatefulWidget {
  const AdminDashboardScreen({super.key});

  @override
  State<AdminDashboardScreen> createState() => _AdminDashboardScreenState();
}

class _AdminDashboardScreenState extends State<AdminDashboardScreen> {
  bool _loading = true;
  String _error = '';
  Map<String, dynamic> _queueStats = {};
  List<Map<String, dynamic>> _jobs = [];
  final _searchController = TextEditingController();
  Timer? _autoRefreshTimer;
  bool _autoRefreshEnabled = true;
  String _selectedStatus = 'all';

  static const _statusOptions = <String>[
    'all',
    'queued',
    'processing',
    'succeeded',
    'failed',
    'dead',
  ];

  @override
  void initState() {
    super.initState();
    _load();
    _startAutoRefresh();
  }

  @override
  void dispose() {
    _autoRefreshTimer?.cancel();
    _searchController.dispose();
    super.dispose();
  }

  void _startAutoRefresh() {
    _autoRefreshTimer?.cancel();
    if (!_autoRefreshEnabled) return;
    _autoRefreshTimer = Timer.periodic(const Duration(seconds: 5), (_) {
      _load(silent: true);
    });
  }

  Future<void> _load({bool silent = false}) async {
    if (!silent) {
      setState(() {
        _loading = true;
        _error = '';
      });
    }
    try {
      final statsResp = await ApiClient.dio.get('/admin/queue-stats');
      final query = <String, dynamic>{'limit': 100};
      if (_selectedStatus != 'all') {
        query['status'] = _selectedStatus;
      }

      final search = _searchController.text.trim();
      List<Map<String, dynamic>> jobs;
      if (search.isNotEmpty) {
        final oneJobResp = await ApiClient.dio.get('/admin/jobs/$search');
        final one = oneJobResp.data['data'] as Map<String, dynamic>? ?? {};
        if (one.isNotEmpty) {
          final status = (one['status']?.toString() ?? '').toLowerCase();
          if (_selectedStatus == 'all' || status == _selectedStatus) {
            jobs = [one];
          } else {
            jobs = [];
          }
        } else {
          jobs = [];
        }
      } else {
        final jobsResp =
            await ApiClient.dio.get('/admin/jobs', queryParameters: query);
        jobs = (jobsResp.data['data'] as List<dynamic>? ?? [])
            .map((e) => e as Map<String, dynamic>)
            .toList();
      }

      _queueStats = statsResp.data['data'] as Map<String, dynamic>? ?? {};
      _jobs = jobs;
    } catch (e) {
      _error = e.toString();
    } finally {
      if (mounted) {
        setState(() {
          if (!silent) {
            _loading = false;
          }
        });
      }
    }
  }

  Future<void> _retryJob(String idempotencyKey) async {
    try {
      await ApiClient.dio.post('/admin/jobs/$idempotencyKey/retry');
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
              content: Text('Job berhasil dimasukkan kembali ke queue')),
        );
      }
      await _load();
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Retry gagal: $e')),
        );
      }
    }
  }

  int _sumMessagesBySuffix(String suffix) {
    var total = 0;
    for (final entry in _queueStats.entries) {
      if (entry.key.endsWith(suffix)) {
        final row = entry.value as Map<String, dynamic>? ?? {};
        total += (row['messages'] as num?)?.toInt() ?? 0;
      }
    }
    return total;
  }

  int _countJobsByStatus(String status) {
    return _jobs.where((j) => (j['status']?.toString() ?? '') == status).length;
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Admin Queue Dashboard'),
        actions: [
          Row(
            children: [
              const Text('Auto 5s'),
              Switch(
                value: _autoRefreshEnabled,
                onChanged: (value) {
                  setState(() => _autoRefreshEnabled = value);
                  _startAutoRefresh();
                },
              ),
            ],
          ),
          IconButton(onPressed: _load, icon: const Icon(Icons.refresh)),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () => _load(),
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
                    children: [
                      Card(
                        child: Padding(
                          padding: const EdgeInsets.all(12),
                          child: Column(
                            children: [
                              TextField(
                                controller: _searchController,
                                decoration: const InputDecoration(
                                  labelText:
                                      'Search by idempotency key (exact)',
                                  prefixIcon: Icon(Icons.search),
                                ),
                                onSubmitted: (_) => _load(),
                              ),
                              const SizedBox(height: 12),
                              DropdownButtonFormField<String>(
                                initialValue: _selectedStatus,
                                decoration: const InputDecoration(
                                    labelText: 'Filter status'),
                                items: _statusOptions
                                    .map((s) => DropdownMenuItem(
                                        value: s, child: Text(s)))
                                    .toList(),
                                onChanged: (value) {
                                  if (value == null) return;
                                  setState(() => _selectedStatus = value);
                                  _load();
                                },
                              ),
                            ],
                          ),
                        ),
                      ),
                      const SizedBox(height: 12),
                      GridView.count(
                        shrinkWrap: true,
                        physics: const NeverScrollableScrollPhysics(),
                        crossAxisCount: 2,
                        crossAxisSpacing: 12,
                        mainAxisSpacing: 12,
                        children: [
                          _MetricCard(
                              title: 'Main Queue',
                              value: _sumMessagesBySuffix('.jobs').toString()),
                          _MetricCard(
                              title: 'Retry Queue',
                              value: _sumMessagesBySuffix('.retry').toString()),
                          _MetricCard(
                              title: 'DLQ Queue',
                              value: _sumMessagesBySuffix('.dlq').toString()),
                          _MetricCard(
                            title: 'Failed/Dead Jobs',
                            value:
                                '${_countJobsByStatus('failed') + _countJobsByStatus('dead')}',
                          ),
                        ],
                      ),
                      const SizedBox(height: 16),
                      Text('Background Jobs',
                          style: Theme.of(context).textTheme.titleLarge),
                      const SizedBox(height: 8),
                      if (_jobs.isEmpty)
                        const Card(
                          child:
                              ListTile(title: Text('Belum ada background job')),
                        ),
                      for (final job in _jobs)
                        Card(
                          child: ListTile(
                            title: Row(
                              children: [
                                Expanded(
                                    child: Text(
                                        job['job_type']?.toString() ?? '-')),
                                _StatusBadge(
                                    status: job['status']?.toString() ?? ''),
                              ],
                            ),
                            subtitle: Text(
                              'idempotency: ${job['idempotency_key']}\nattempts: ${job['attempts']}',
                            ),
                            isThreeLine: true,
                            trailing: _canRetry(job)
                                ? FilledButton.tonal(
                                    onPressed: () => _retryJob(
                                        job['idempotency_key']?.toString() ??
                                            ''),
                                    child: const Text('Retry'),
                                  )
                                : null,
                          ),
                        ),
                    ],
                  ),
      ),
    );
  }

  bool _canRetry(Map<String, dynamic> job) {
    final status = job['status']?.toString() ?? '';
    final key = job['idempotency_key']?.toString() ?? '';
    return key.isNotEmpty && (status == 'failed' || status == 'dead');
  }
}

class _MetricCard extends StatelessWidget {
  final String title;
  final String value;

  const _MetricCard({required this.title, required this.value});

  @override
  Widget build(BuildContext context) {
    // Kartu metrik reusable untuk ringkasan data dashboard.
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(title, style: Theme.of(context).textTheme.titleMedium),
            const Spacer(),
            Text(value, style: Theme.of(context).textTheme.headlineSmall),
          ],
        ),
      ),
    );
  }
}

class _StatusBadge extends StatelessWidget {
  final String status;

  const _StatusBadge({required this.status});

  @override
  Widget build(BuildContext context) {
    final normalized = status.toLowerCase();
    final color = switch (normalized) {
      'queued' => Colors.blue,
      'processing' => Colors.orange,
      'succeeded' => Colors.green,
      'failed' => Colors.red,
      'dead' => Colors.purple,
      _ => Colors.grey,
    };
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.15),
        borderRadius: BorderRadius.circular(999),
      ),
      child: Text(
        normalized,
        style: TextStyle(
          color: color,
          fontWeight: FontWeight.w600,
          fontSize: 12,
        ),
      ),
    );
  }
}
