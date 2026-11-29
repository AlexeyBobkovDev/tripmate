import 'package:material_ui/material_ui.dart';

import 'tokens.dart';

/// A ThemeData is expensive to build (schemes, text theme, component themes)
/// and identical for a given brightness, so each one is built once and reused.
final _themes = <Brightness, ThemeData>{};

ThemeData buildAppTheme(Brightness brightness) =>
    _themes.putIfAbsent(brightness, () => _buildAppTheme(brightness));

ThemeData _buildAppTheme(Brightness brightness) {
  final c = brightness == Brightness.dark ? TmColors.dark : TmColors.light;
  final scheme = brightness == Brightness.dark
      ? ColorScheme.dark(
          primary: c.accent,
          onPrimary: c.onAccent,
          primaryContainer: c.accentSoft,
          onPrimaryContainer: c.accentDeep,
          secondary: c.success,
          onSecondary: c.onAccent,
          secondaryContainer: c.successSoft,
          onSecondaryContainer: c.success,
          surface: c.surface,
          onSurface: c.ink,
          onSurfaceVariant: c.muted,
          surfaceContainerLowest: c.bg,
          surfaceContainerLow: c.surface,
          surfaceContainer: c.sunken,
          surfaceContainerHigh: c.sunken,
          surfaceContainerHighest: c.sunken,
          outline: c.borderStrong,
          outlineVariant: c.border,
          error: const Color(0xFFFFB4AB),
          onError: const Color(0xFF690005),
          shadow: c.shadow,
        )
      : ColorScheme.light(
          primary: c.accent,
          onPrimary: c.onAccent,
          primaryContainer: c.accentSoft,
          onPrimaryContainer: c.accentDeep,
          secondary: c.success,
          onSecondary: c.onAccent,
          secondaryContainer: c.successSoft,
          onSecondaryContainer: c.success,
          surface: c.surface,
          onSurface: c.ink,
          onSurfaceVariant: c.muted,
          surfaceContainerLowest: c.bg,
          surfaceContainerLow: c.surface,
          surfaceContainer: c.sunken,
          surfaceContainerHigh: c.sunken,
          surfaceContainerHighest: c.sunken,
          outline: c.borderStrong,
          outlineVariant: c.border,
          error: const Color(0xFFB3261E),
          onError: Colors.white,
          shadow: c.shadow,
        );

  final textTheme = _textTheme(c);
  final base = ThemeData(
    brightness: brightness,
    useMaterial3: true,
    colorScheme: scheme,
    scaffoldBackgroundColor: c.bg,
    canvasColor: c.bg,
    splashFactory: InkSparkle.splashFactory,
    visualDensity: VisualDensity.standard,
  );

  return base.copyWith(
    textTheme: textTheme,
    primaryTextTheme: textTheme,
    extensions: [c],
    appBarTheme: AppBarTheme(
      backgroundColor: c.bg,
      surfaceTintColor: Colors.transparent,
      foregroundColor: c.ink,
      elevation: 0,
      scrolledUnderElevation: 0,
      centerTitle: false,
      titleTextStyle: textTheme.titleLarge,
      iconTheme: IconThemeData(color: c.ink, size: 22),
    ),
    dividerTheme: DividerThemeData(color: c.border, thickness: 1, space: 1),
    iconTheme: IconThemeData(color: c.ink, size: 22),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: c.accent,
        foregroundColor: c.onAccent,
        minimumSize: const Size(64, 52),
        padding: const EdgeInsets.symmetric(horizontal: TmSpace.x6),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(TmRadius.sm),
        ),
        textStyle: textTheme.labelLarge,
        elevation: 0,
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        foregroundColor: c.ink,
        minimumSize: const Size(64, 52),
        padding: const EdgeInsets.symmetric(horizontal: TmSpace.x5),
        side: BorderSide(color: c.borderStrong),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(TmRadius.sm),
        ),
        textStyle: textTheme.labelLarge,
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        foregroundColor: c.accentDeep,
        minimumSize: const Size(44, 44),
        textStyle: textTheme.labelLarge,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(TmRadius.sm),
        ),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: c.surface,
      contentPadding: const EdgeInsets.symmetric(
        horizontal: TmSpace.x4,
        vertical: TmSpace.x4,
      ),
      hintStyle: textTheme.bodyMedium?.copyWith(color: c.faint),
      labelStyle: textTheme.bodyMedium?.copyWith(color: c.muted),
      floatingLabelStyle: textTheme.labelLarge?.copyWith(color: c.accentDeep),
      border: OutlineInputBorder(
        borderRadius: BorderRadius.circular(TmRadius.sm),
        borderSide: BorderSide(color: c.border),
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(TmRadius.sm),
        borderSide: BorderSide(color: c.border),
      ),
      focusedBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(TmRadius.sm),
        borderSide: BorderSide(color: c.accent, width: 1.6),
      ),
      errorBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(TmRadius.sm),
        borderSide: BorderSide(color: scheme.error),
      ),
      focusedErrorBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(TmRadius.sm),
        borderSide: BorderSide(color: scheme.error, width: 1.6),
      ),
      errorStyle: textTheme.bodySmall?.copyWith(color: scheme.error),
    ),
    chipTheme: ChipThemeData(
      backgroundColor: c.surface,
      selectedColor: c.accentSoft,
      disabledColor: c.sunken,
      side: BorderSide(color: c.border),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(TmRadius.pill),
      ),
      labelStyle: textTheme.labelLarge,
      padding: const EdgeInsets.symmetric(horizontal: TmSpace.x3, vertical: 6),
    ),
    navigationBarTheme: NavigationBarThemeData(
      backgroundColor: c.surface,
      surfaceTintColor: Colors.transparent,
      indicatorColor: c.accentSoft,
      height: 68,
      elevation: 0,
      labelTextStyle: WidgetStateProperty.resolveWith((states) {
        final selected = states.contains(WidgetState.selected);
        return textTheme.labelSmall?.copyWith(
          color: selected ? c.accentDeep : c.muted,
          fontSize: 11.5,
          letterSpacing: 0.2,
        );
      }),
      iconTheme: WidgetStateProperty.resolveWith((states) {
        final selected = states.contains(WidgetState.selected);
        return IconThemeData(
          size: 23,
          color: selected ? c.accentDeep : c.muted,
        );
      }),
    ),
    bottomSheetTheme: BottomSheetThemeData(
      backgroundColor: c.surface,
      surfaceTintColor: Colors.transparent,
      modalBackgroundColor: c.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(24)),
      ),
      showDragHandle: true,
      dragHandleColor: c.borderStrong,
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: c.surface,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(TmRadius.md),
      ),
      titleTextStyle: textTheme.headlineSmall,
      contentTextStyle: textTheme.bodyMedium,
    ),
    snackBarTheme: SnackBarThemeData(
      backgroundColor: c.ink,
      contentTextStyle: textTheme.bodyMedium?.copyWith(color: c.bg),
      behavior: SnackBarBehavior.floating,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(TmRadius.sm),
      ),
    ),
    progressIndicatorTheme: ProgressIndicatorThemeData(
      color: c.accent,
      linearTrackColor: c.sunken,
      circularTrackColor: c.sunken,
    ),
    datePickerTheme: DatePickerThemeData(
      backgroundColor: c.surface,
      surfaceTintColor: Colors.transparent,
      headerBackgroundColor: c.bg,
      headerForegroundColor: c.ink,
      dayForegroundColor: WidgetStateProperty.resolveWith((states) {
        if (states.contains(WidgetState.selected)) return c.onAccent;
        if (states.contains(WidgetState.disabled)) return c.faint;
        return c.ink;
      }),
      dayBackgroundColor: WidgetStateProperty.resolveWith((states) {
        if (states.contains(WidgetState.selected)) return c.accent;
        return Colors.transparent;
      }),
      todayForegroundColor: WidgetStateProperty.resolveWith((states) {
        if (states.contains(WidgetState.selected)) return c.onAccent;
        return c.accentDeep;
      }),
      todayBorder: BorderSide(color: c.accent),
      rangeSelectionBackgroundColor: c.accentSoft,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(TmRadius.md),
      ),
    ),
    timePickerTheme: TimePickerThemeData(
      backgroundColor: c.surface,
      hourMinuteColor: c.sunken,
      hourMinuteTextColor: c.ink,
      dialBackgroundColor: c.sunken,
      dialHandColor: c.accent,
      entryModeIconColor: c.muted,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(TmRadius.md),
      ),
    ),
    pageTransitionsTheme: const PageTransitionsTheme(
      builders: {
        TargetPlatform.android: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.iOS: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.macOS: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.linux: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.windows: FadeForwardsPageTransitionsBuilder(),
      },
    ),
  );
}

TextTheme _textTheme(TmColors c) {
  TextStyle display(
    double size, {
    double height = 1.04,
    double spacing = -0.6,
  }) {
    return TextStyle(
      fontFamily: TmFonts.display,
      fontSize: size,
      height: height,
      fontWeight: FontWeight.w700,
      letterSpacing: spacing,
      color: c.ink,
      // Inter is variable: a large optical size and a display weight give
      // headings their own voice without a second font file to load.
      fontVariations: const [
        FontVariation('opsz', 32),
        FontVariation('wght', 700),
      ],
    );
  }

  return TextTheme(
    displayLarge: display(42, spacing: -0.9),
    displayMedium: display(34, spacing: -0.6),
    displaySmall: display(28, spacing: -0.4),
    headlineLarge: display(26, height: 1.12, spacing: -0.3),
    headlineMedium: display(23, height: 1.15, spacing: -0.2),
    headlineSmall: display(20, height: 1.2, spacing: -0.1),
    titleLarge: TextStyle(
      fontFamily: TmFonts.text,
      fontSize: 18,
      height: 1.3,
      fontWeight: FontWeight.w600,
      letterSpacing: -0.1,
      color: c.ink,
    ),
    titleMedium: TextStyle(
      fontFamily: TmFonts.text,
      fontSize: 16,
      height: 1.3,
      fontWeight: FontWeight.w600,
      color: c.ink,
    ),
    titleSmall: TextStyle(
      fontFamily: TmFonts.text,
      fontSize: 14,
      height: 1.3,
      fontWeight: FontWeight.w600,
      color: c.ink,
    ),
    bodyLarge: TextStyle(
      fontFamily: TmFonts.text,
      fontSize: 16,
      height: 1.5,
      fontWeight: FontWeight.w400,
      color: c.ink,
    ),
    bodyMedium: TextStyle(
      fontFamily: TmFonts.text,
      fontSize: 15,
      height: 1.5,
      fontWeight: FontWeight.w400,
      color: c.ink,
    ),
    bodySmall: TextStyle(
      fontFamily: TmFonts.text,
      fontSize: 13,
      height: 1.45,
      fontWeight: FontWeight.w400,
      color: c.muted,
    ),
    labelLarge: TextStyle(
      fontFamily: TmFonts.text,
      fontSize: 14.5,
      height: 1.2,
      fontWeight: FontWeight.w600,
      letterSpacing: 0.1,
      color: c.ink,
    ),
    labelMedium: TextStyle(
      fontFamily: TmFonts.text,
      fontSize: 12.5,
      height: 1.2,
      fontWeight: FontWeight.w600,
      letterSpacing: 0.2,
      color: c.muted,
    ),
    labelSmall: TextStyle(
      fontFamily: TmFonts.text,
      fontSize: 11.5,
      height: 1.2,
      fontWeight: FontWeight.w600,
      letterSpacing: 1.0,
      color: c.muted,
    ),
  );
}
