import 'package:material_ui/material_ui.dart';

import 'app_scope.dart';
import 'core/state/app_state.dart';
import 'core/theme/theme.dart';
import 'core/theme/tokens.dart';
import 'features/onboarding/welcome_screen.dart';
import 'features/shell/home_shell.dart';
import 'widgets/city_illustration.dart';

class TripMateApp extends StatefulWidget {
  const TripMateApp({super.key, required this.state});

  final AppState state;

  @override
  State<TripMateApp> createState() => _TripMateAppState();
}

class _TripMateAppState extends State<TripMateApp> {
  @override
  void initState() {
    super.initState();
    widget.state.init();
  }

  @override
  Widget build(BuildContext context) {
    return AppScope(
      state: widget.state,
      child: MaterialApp(
        title: 'TripMate',
        debugShowCheckedModeBanner: false,
        theme: buildAppTheme(Brightness.light),
        darkTheme: buildAppTheme(Brightness.dark),
        themeMode: ThemeMode.system,
        locale: const Locale('ru'),
        supportedLocales: const [Locale('ru')],
        localizationsDelegates: GlobalMaterialLocalizations.delegates,
        home: const _RootScreen(),
      ),
    );
  }
}

/// Listens to [AppState] itself, so a trip or profile update rebuilds only this
/// screen and not the MaterialApp, its theme and its navigator around it.
class _RootScreen extends StatelessWidget {
  const _RootScreen();

  @override
  Widget build(BuildContext context) {
    final state = AppScope.of(context);
    return KeyedSubtree(
      key: ValueKey('tripmate-${state.hasSession}'),
      child: state.initializing
          ? const SplashScreen()
          : state.hasSession
          ? const HomeShell()
          : const WelcomeScreen(),
    );
  }
}

class SplashScreen extends StatelessWidget {
  const SplashScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Scaffold(
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(TmSpace.page),
          child: Column(
            children: [
              const Spacer(),
              Container(
                width: 64,
                height: 64,
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  color: c.accent,
                  borderRadius: BorderRadius.circular(TmRadius.md),
                  boxShadow: TmShadows.soft(c),
                ),
                child: Text(
                  'T',
                  style: TextStyle(
                    fontFamily: TmFonts.display,
                    fontSize: 34,
                    height: 1.1,
                    fontWeight: FontWeight.w600,
                    color: c.onAccent,
                  ),
                ),
              ),
              const SizedBox(height: TmSpace.x4),
              Text(
                'TripMate',
                style: Theme.of(context).textTheme.headlineSmall,
              ),
              const SizedBox(height: TmSpace.x2),
              Text(
                'Собираем ваш маршрут',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const Spacer(),
              ClipRRect(
                borderRadius: BorderRadius.circular(TmRadius.md),
                child: const CityIllustration(height: 180),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
