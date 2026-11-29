import 'package:material_ui/material_ui.dart';

import '../../core/models/models.dart';
import '../../core/theme/tokens.dart';
import '../profile/profile_screen.dart';
import '../trip_detail/trip_detail_screen.dart';
import '../trips/create_trip_screen.dart';
import '../trips/trips_screen.dart';

class HomeShell extends StatefulWidget {
  const HomeShell({super.key});

  @override
  State<HomeShell> createState() => _HomeShellState();
}

class _HomeShellState extends State<HomeShell> {
  int _index = 0;
  bool _profileVisited = false;

  void _selectTab(int value) {
    setState(() {
      _index = value;
      if (value == 1) _profileVisited = true;
    });
  }

  Future<void> _openCreateTrip() async {
    final trip = await Navigator.of(context).push<Trip>(
      MaterialPageRoute<Trip>(builder: (_) => const CreateTripScreen()),
    );
    if (trip != null && mounted) {
      Navigator.of(context).push<void>(
        MaterialPageRoute<void>(builder: (_) => TripDetailScreen(trip: trip)),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Scaffold(
      body: IndexedStack(
        index: _index,
        children: [
          TripsScreen(
            onCreateTrip: _openCreateTrip,
            onOpenProfile: () => _selectTab(1),
          ),
          // The profile tab is built on first visit only, so its form, its
          // controllers and its two text fields cost nothing until then.
          _profileVisited ? const ProfileScreen() : const SizedBox.shrink(),
        ],
      ),
      floatingActionButton: _index == 0
          ? FloatingActionButton.extended(
              onPressed: _openCreateTrip,
              backgroundColor: c.accent,
              foregroundColor: c.onAccent,
              elevation: 2,
              icon: const Icon(Icons.add_rounded, size: 20),
              label: const Text('Новая поездка'),
            )
          : null,
      bottomNavigationBar: DecoratedBox(
        decoration: BoxDecoration(
          border: Border(top: BorderSide(color: c.border)),
        ),
        child: NavigationBar(
          selectedIndex: _index,
          onDestinationSelected: _selectTab,
          labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
          destinations: const [
            NavigationDestination(
              icon: Icon(Icons.route_outlined),
              selectedIcon: Icon(Icons.route_rounded),
              label: 'Поездки',
            ),
            NavigationDestination(
              icon: Icon(Icons.person_outline_rounded),
              selectedIcon: Icon(Icons.person_rounded),
              label: 'Профиль',
            ),
          ],
        ),
      ),
    );
  }
}
