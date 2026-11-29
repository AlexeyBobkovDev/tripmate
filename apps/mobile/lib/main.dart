import 'package:flutter/foundation.dart';
import 'package:flutter/semantics.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'app.dart';
import 'core/api/api_client.dart';
import 'core/session/session_store.dart';
import 'core/state/app_state.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  if (kIsWeb) {
    // On the web, Flutter hides the accessibility tree behind an off-screen
    // "Enable accessibility" button that a screen reader cannot reach. Turn
    // semantics on at startup so assistive tech and keyboard users get the
    // widgets immediately.
    SemanticsBinding.instance.ensureSemantics();
  }
  // Тревел-приложение почти не использует растровые картинки: держим маленький
  // кэш, чтобы экономить оперативную память на телефоне.
  PaintingBinding.instance.imageCache.maximumSize = 30;
  PaintingBinding.instance.imageCache.maximumSizeBytes = 20 << 20;
  final prefs = await SharedPreferences.getInstance();
  final state = AppState(
    api: ApiClient(baseUrl: defaultApiBaseUrl()),
    store: SessionStore(prefs),
  );
  runApp(TripMateApp(state: state));
}
