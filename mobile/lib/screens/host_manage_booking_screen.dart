import 'package:flutter/material.dart';

class HostManageBookingScreen extends StatelessWidget {
  const HostManageBookingScreen({super.key});

  @override
  Widget build(BuildContext context) {
    // Placeholder halaman manajemen booking milik host.
    return Scaffold(
      appBar: AppBar(title: const Text('Manage Booking')),
      body: const Center(
        child: Text('Daftar booking masuk untuk host akan tampil di sini.'),
      ),
    );
  }
}
