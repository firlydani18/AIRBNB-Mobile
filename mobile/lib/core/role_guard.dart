import 'package:hive_flutter/hive_flutter.dart';

class RoleGuard {
  static String currentRole() {
    final box = Hive.box('app_box');
    return (box.get('user_role') as String? ?? 'guest').toLowerCase();
  }

  static bool isAdminOrSuperAdmin() {
    final role = currentRole();
    return role == 'admin' || role == 'superadmin';
  }

  static bool isHostOrAbove() {
    final role = currentRole();
    return role == 'host' || role == 'admin' || role == 'superadmin';
  }
}
