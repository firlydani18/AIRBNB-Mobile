import 'package:flutter/material.dart';

class HostAddPropertyScreen extends StatelessWidget {
  const HostAddPropertyScreen({super.key});

  @override
  Widget build(BuildContext context) {
    // Form tambah property untuk role host (versi UI starter).
    return Scaffold(
      appBar: AppBar(title: const Text('Add Property')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: const [
          TextField(decoration: InputDecoration(labelText: 'Title')),
          SizedBox(height: 12),
          TextField(decoration: InputDecoration(labelText: 'Location')),
          SizedBox(height: 12),
          TextField(decoration: InputDecoration(labelText: 'Price per night')),
        ],
      ),
    );
  }
}
