import 'dart:async';

class Debouncer {
  final Duration delay;
  Timer? _timer;

  Debouncer({this.delay = const Duration(milliseconds: 450)});

  // call akan menunda eksekusi action sesuai durasi delay.
  void call(void Function() action) {
    _timer?.cancel();
    _timer = Timer(delay, action);
  }

  // dispose membersihkan timer saat widget dihancurkan.
  void dispose() {
    _timer?.cancel();
  }
}
