import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

class ProfileScreen extends StatelessWidget {
  const ProfileScreen({super.key});

  @override
  Widget build(BuildContext context) {
    // Menu pintasan fitur user/host/admin dalam satu halaman profil.
    return Scaffold(
      appBar: AppBar(title: const Text('Profile')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          const ListTile(
            leading: CircleAvatar(child: Icon(Icons.person_outline)),
            title: Text('Guest Demo'),
            subtitle: Text('guest@demo.com'),
          ),
          const SizedBox(height: 8),
          Card(
            child: Column(
              children: [
                ListTile(
                  leading: const Icon(Icons.favorite_outline),
                  title: const Text('Wishlist'),
                  onTap: () => context.push('/wishlist'),
                ),
                ListTile(
                  leading: const Icon(Icons.calendar_month_outlined),
                  title: const Text('Booking History'),
                  onTap: () => context.push('/bookings'),
                ),
                ListTile(
                  leading: const Icon(Icons.notifications_none_outlined),
                  title: const Text('Notifications'),
                  onTap: () => context.push('/notifications'),
                ),
                ListTile(
                  leading: const Icon(Icons.chat_bubble_outline),
                  title: const Text('Chat'),
                  onTap: () => context.push('/chat'),
                ),
                ListTile(
                  leading: const Icon(Icons.home_work_outlined),
                  title: const Text('Host: Add Property'),
                  onTap: () => context.push('/host/add-property'),
                ),
                ListTile(
                  leading: const Icon(Icons.assignment_outlined),
                  title: const Text('Host: Manage Booking'),
                  onTap: () => context.push('/host/manage-booking'),
                ),
                ListTile(
                  leading: const Icon(Icons.admin_panel_settings_outlined),
                  title: const Text('Admin Dashboard'),
                  onTap: () => context.push('/admin/dashboard'),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
