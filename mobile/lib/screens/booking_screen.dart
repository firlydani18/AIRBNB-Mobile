import 'package:flutter/material.dart';
import '../services/api_client.dart';

class BookingScreen extends StatefulWidget {
  final int propertyId;

  const BookingScreen({super.key, required this.propertyId});

  @override
  State<BookingScreen> createState() => _BookingScreenState();
}

class _BookingScreenState extends State<BookingScreen> {
  final _checkInController = TextEditingController(text: '2026-06-01');
  final _checkOutController = TextEditingController(text: '2026-06-03');
  int _guestCount = 2;
  bool _loading = false;
  String _message = '';

  @override
  void dispose() {
    _checkInController.dispose();
    _checkOutController.dispose();
    super.dispose();
  }

  Future<void> _createBooking() async {
    // Demo flow:
    // 1) Buat booking dari input user
    // 2) Simulasikan pembayaran via endpoint mock
    setState(() {
      _loading = true;
      _message = '';
    });
    try {
      final bookingResp = await ApiClient.dio.post(
        '/bookings',
        data: {
          'property_id': widget.propertyId,
          'check_in_date': _checkInController.text.trim(),
          'check_out_date': _checkOutController.text.trim(),
          'guest_count': _guestCount,
        },
      );
      final booking = bookingResp.data['data'] as Map<String, dynamic>;
      final bookingId = booking['id'];

      await ApiClient.dio.post(
        '/payments/mock/pay',
        data: {'booking_id': bookingId},
      );
      setState(() {
        _message =
            'Booking berhasil dibuat dan langsung dibayar via mock payment.';
      });
    } catch (e) {
      setState(() {
        _message = e.toString();
      });
    } finally {
      setState(() {
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Booking')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text('Property ID: ${widget.propertyId}',
              style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 12),
          TextField(
            controller: _checkInController,
            decoration:
                const InputDecoration(labelText: 'Check-in (YYYY-MM-DD)'),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _checkOutController,
            decoration:
                const InputDecoration(labelText: 'Check-out (YYYY-MM-DD)'),
          ),
          const SizedBox(height: 12),
          DropdownButtonFormField<int>(
            initialValue: _guestCount,
            items: List.generate(
              10,
              (index) => DropdownMenuItem(
                  value: index + 1, child: Text('${index + 1} guest')),
            ),
            onChanged: (value) {
              if (value != null) {
                setState(() => _guestCount = value);
              }
            },
            decoration: const InputDecoration(labelText: 'Guest count'),
          ),
          const SizedBox(height: 16),
          FilledButton(
            onPressed: _loading ? null : _createBooking,
            child: _loading
                ? const Text('Processing...')
                : const Text('Book & Pay (Mock)'),
          ),
          if (_message.isNotEmpty) ...[
            const SizedBox(height: 12),
            Text(_message),
          ],
        ],
      ),
    );
  }
}
