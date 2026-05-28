import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:hive_flutter/hive_flutter.dart';
import 'routes/app_router.dart';
import 'theme/app_theme.dart';

Future<void> main() async {
  // Inisialisasi Flutter binding sebelum akses plugin async.
  WidgetsFlutterBinding.ensureInitialized();
  // Hive dipakai untuk penyimpanan lokal sederhana (token, preferensi, dsb).
  await Hive.initFlutter();
  await Hive.openBox('app_box');
  runApp(const ProviderScope(child: MobileAirbnbApp()));
}

class MobileAirbnbApp extends ConsumerWidget {
  const MobileAirbnbApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    // App memakai router declarative + support light/dark theme.
    return MaterialApp.router(
      debugShowCheckedModeBanner: false,
      title: 'Mobile Airbnb',
      theme: AppTheme.light(),
      darkTheme: AppTheme.dark(),
      routerConfig: appRouter,
    );
  }
}
