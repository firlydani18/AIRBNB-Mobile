import 'package:flutter/material.dart';

class ChatScreen extends StatelessWidget {
  const ChatScreen({super.key});

  @override
  Widget build(BuildContext context) {
    // UI chat dasar; integrasi websocket client dapat ditambahkan di fase lanjutan.
    return Scaffold(
      appBar: AppBar(title: const Text('Chat')),
      body: Column(
        children: [
          const Expanded(
            child: Center(
              child: Text(
                'Realtime chat (WebSocket) siap diintegrasikan ke endpoint backend.',
              ),
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(12),
            child: Row(
              children: [
                Expanded(
                  child: TextField(
                    decoration: InputDecoration(
                      hintText: 'Tulis pesan...',
                      border: OutlineInputBorder(
                        borderRadius: BorderRadius.circular(14),
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                FilledButton(onPressed: () {}, child: const Icon(Icons.send)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
