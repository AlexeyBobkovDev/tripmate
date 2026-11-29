import 'package:material_ui/material_ui.dart';

/// Design tokens for the "Warm Itinerary" direction.
///
/// One accent, warm paper neutrals and a single variable sans face whose
/// optical size and weight carry both headings and body text.
@immutable
class TmColors extends ThemeExtension<TmColors> {
  const TmColors({
    required this.bg,
    required this.surface,
    required this.sunken,
    required this.ink,
    required this.muted,
    required this.faint,
    required this.accent,
    required this.accentDeep,
    required this.accentSoft,
    required this.border,
    required this.borderStrong,
    required this.success,
    required this.successSoft,
    required this.onAccent,
    required this.shadow,
  });

  final Color bg;
  final Color surface;
  final Color sunken;
  final Color ink;
  final Color muted;
  final Color faint;
  final Color accent;
  final Color accentDeep;
  final Color accentSoft;
  final Color border;
  final Color borderStrong;
  final Color success;
  final Color successSoft;
  final Color onAccent;
  final Color shadow;

  static const light = TmColors(
    bg: Color(0xFFFBF7F0),
    surface: Color(0xFFFFFDF9),
    sunken: Color(0xFFF3EBDD),
    ink: Color(0xFF1F2A24),
    muted: Color(0xFF56645B),
    faint: Color(0xFF7C877F),
    accent: Color(0xFFB44E22),
    accentDeep: Color(0xFF8F3B18),
    accentSoft: Color(0xFFF3DFD2),
    border: Color(0xFFE6DBC9),
    borderStrong: Color(0xFFD0C0A8),
    success: Color(0xFF2A6549),
    successSoft: Color(0xFFE1EDE3),
    onAccent: Color(0xFFFFF8F1),
    shadow: Color(0x1F3B2A14),
  );

  static const dark = TmColors(
    bg: Color(0xFF121714),
    surface: Color(0xFF1B231E),
    sunken: Color(0xFF232C25),
    ink: Color(0xFFF3EDE2),
    muted: Color(0xFFB4BFB6),
    faint: Color(0xFF8D998F),
    accent: Color(0xFFE08150),
    accentDeep: Color(0xFFF0A377),
    accentSoft: Color(0xFF3A2A21),
    border: Color(0xFF2E392F),
    borderStrong: Color(0xFF425043),
    success: Color(0xFF8BD3AC),
    successSoft: Color(0xFF1F3528),
    onAccent: Color(0xFF1A1209),
    shadow: Color(0x66000000),
  );

  @override
  TmColors copyWith({
    Color? bg,
    Color? surface,
    Color? sunken,
    Color? ink,
    Color? muted,
    Color? faint,
    Color? accent,
    Color? accentDeep,
    Color? accentSoft,
    Color? border,
    Color? borderStrong,
    Color? success,
    Color? successSoft,
    Color? onAccent,
    Color? shadow,
  }) {
    return TmColors(
      bg: bg ?? this.bg,
      surface: surface ?? this.surface,
      sunken: sunken ?? this.sunken,
      ink: ink ?? this.ink,
      muted: muted ?? this.muted,
      faint: faint ?? this.faint,
      accent: accent ?? this.accent,
      accentDeep: accentDeep ?? this.accentDeep,
      accentSoft: accentSoft ?? this.accentSoft,
      border: border ?? this.border,
      borderStrong: borderStrong ?? this.borderStrong,
      success: success ?? this.success,
      successSoft: successSoft ?? this.successSoft,
      onAccent: onAccent ?? this.onAccent,
      shadow: shadow ?? this.shadow,
    );
  }

  @override
  TmColors lerp(ThemeExtension<TmColors>? other, double t) {
    if (other is! TmColors) return this;
    return TmColors(
      bg: Color.lerp(bg, other.bg, t)!,
      surface: Color.lerp(surface, other.surface, t)!,
      sunken: Color.lerp(sunken, other.sunken, t)!,
      ink: Color.lerp(ink, other.ink, t)!,
      muted: Color.lerp(muted, other.muted, t)!,
      faint: Color.lerp(faint, other.faint, t)!,
      accent: Color.lerp(accent, other.accent, t)!,
      accentDeep: Color.lerp(accentDeep, other.accentDeep, t)!,
      accentSoft: Color.lerp(accentSoft, other.accentSoft, t)!,
      border: Color.lerp(border, other.border, t)!,
      borderStrong: Color.lerp(borderStrong, other.borderStrong, t)!,
      success: Color.lerp(success, other.success, t)!,
      successSoft: Color.lerp(successSoft, other.successSoft, t)!,
      onAccent: Color.lerp(onAccent, other.onAccent, t)!,
      shadow: Color.lerp(shadow, other.shadow, t)!,
    );
  }
}

extension TmColorsContext on BuildContext {
  TmColors get colors => Theme.of(this).extension<TmColors>()!;
}

abstract final class TmFonts {
  static const display = 'Inter';
  static const text = 'Inter';
}

abstract final class TmSpace {
  static const x1 = 4.0;
  static const x2 = 8.0;
  static const x3 = 12.0;
  static const x4 = 16.0;
  static const x5 = 20.0;
  static const x6 = 24.0;
  static const x8 = 32.0;
  static const x10 = 40.0;
  static const x12 = 48.0;
  static const page = 20.0;
}

abstract final class TmRadius {
  static const sm = 12.0;
  static const md = 18.0;
  static const pill = 999.0;
}

abstract final class TmShadows {
  static List<BoxShadow> soft(TmColors c) => [
    BoxShadow(color: c.shadow, blurRadius: 18, offset: const Offset(0, 6)),
  ];

  static List<BoxShadow> lifted(TmColors c) => [
    BoxShadow(color: c.shadow, blurRadius: 32, offset: const Offset(0, 14)),
  ];
}

abstract final class TmDuration {
  static const quick = Duration(milliseconds: 140);
  static const base = Duration(milliseconds: 220);
  static const slow = Duration(milliseconds: 380);
}
