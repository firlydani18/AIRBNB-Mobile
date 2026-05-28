import 'package:go_router/go_router.dart';
import '../core/role_guard.dart';
import '../screens/access_denied_screen.dart';
import '../screens/admin_dashboard_screen.dart';
import '../screens/booking_history_screen.dart';
import '../screens/booking_screen.dart';
import '../screens/chat_screen.dart';
import '../screens/home_screen.dart';
import '../screens/host_add_property_screen.dart';
import '../screens/host_manage_booking_screen.dart';
import '../screens/login_screen.dart';
import '../screens/notifications_screen.dart';
import '../screens/profile_screen.dart';
import '../screens/property_detail_screen.dart';
import '../screens/register_screen.dart';
import '../screens/wishlist_screen.dart';

final GoRouter appRouter = GoRouter(
  // Default diarahkan ke login agar alur auth lebih jelas saat pertama buka.
  initialLocation: '/login',
  routes: [
    GoRoute(path: '/login', builder: (_, __) => const LoginScreen()),
    GoRoute(path: '/register', builder: (_, __) => const RegisterScreen()),
    GoRoute(path: '/home', builder: (_, __) => const HomeScreen()),
    GoRoute(path: '/profile', builder: (_, __) => const ProfileScreen()),
    GoRoute(
        path: '/bookings', builder: (_, __) => const BookingHistoryScreen()),
    GoRoute(
        path: '/notifications',
        builder: (_, __) => const NotificationsScreen()),
    GoRoute(path: '/wishlist', builder: (_, __) => const WishlistScreen()),
    GoRoute(path: '/chat', builder: (_, __) => const ChatScreen()),
    GoRoute(
      path: '/host/add-property',
      builder: (_, __) => const HostAddPropertyScreen(),
    ),
    GoRoute(
      path: '/host/manage-booking',
      builder: (_, __) => const HostManageBookingScreen(),
    ),
    GoRoute(
      path: '/admin/dashboard',
      redirect: (_, __) => RoleGuard.isAdminOrSuperAdmin() ? null : '/home',
      builder: (_, __) {
        if (!RoleGuard.isAdminOrSuperAdmin()) {
          return const AccessDeniedScreen();
        }
        return const AdminDashboardScreen();
      },
    ),
    GoRoute(
      path: '/property/:id',
      builder: (_, state) =>
          PropertyDetailScreen(id: state.pathParameters['id'] ?? ''),
    ),
    GoRoute(
      path: '/booking/:propertyId',
      builder: (_, state) {
        final propertyId =
            int.tryParse(state.pathParameters['propertyId'] ?? '') ?? 0;
        return BookingScreen(propertyId: propertyId);
      },
    ),
  ],
);
