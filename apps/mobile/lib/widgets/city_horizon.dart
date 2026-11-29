import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import '../core/theme/tokens.dart';

/// The recurring brand motif: a quiet painted skyline of the destination.
///
/// Three layers of silhouette step back into a warm sky, like the opening page
/// of a travel journal. It is a single [CustomPaint] — no bitmaps, nothing to
/// decode, so it costs almost nothing in memory on a phone.
class CityHorizon extends StatelessWidget {
  const CityHorizon({super.key, required this.city, this.showSun = true});

  final String city;
  final bool showSun;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final dark = Theme.of(context).brightness == Brightness.dark;
    // The skyline is pure vector art that only changes with the theme. Its own
    // layer keeps every card rebuild from re-rasterising it.
    return RepaintBoundary(
      child: CustomPaint(
        painter: _HorizonPainter(
          ink: c.ink,
          accent: c.accent,
          skyTop: dark ? c.sunken : c.accentSoft,
          skyBottom: c.bg,
          variant: _variantFor(city),
          showSun: showSun,
        ),
        child: const SizedBox.expand(),
      ),
    );
  }
}

enum _Variant { nizhny, moscow, petersburg, generic }

_Variant _variantFor(String city) {
  final value = city.toLowerCase();
  if (value.contains('нижн') || value.contains('nizhny'))
    return _Variant.nizhny;
  if (value.contains('моск') || value.contains('moscow'))
    return _Variant.moscow;
  if (value.contains('петер') ||
      value.contains('petersburg') ||
      value.contains('спб')) {
    return _Variant.petersburg;
  }
  return _Variant.generic;
}

class _HorizonPainter extends CustomPainter {
  _HorizonPainter({
    required this.ink,
    required this.accent,
    required this.skyTop,
    required this.skyBottom,
    required this.variant,
    required this.showSun,
  });

  final Color ink;
  final Color accent;
  final Color skyTop;
  final Color skyBottom;
  final _Variant variant;
  final bool showSun;

  @override
  void paint(Canvas canvas, Size size) {
    final w = size.width;
    final h = size.height;
    if (w <= 0 || h <= 0) return;

    _paintSky(canvas, size);
    if (showSun) _paintSun(canvas, size);

    final horizon = h * 0.80;

    // Far band: distant rooftops that dissolve into the sky.
    canvas.drawPath(
      _band(size, horizon - h * 0.055, h * 0.30, 17),
      Paint()..color = ink.withValues(alpha: 0.07),
    );
    // Middle band: the old town.
    canvas.drawPath(
      _band(size, horizon - h * 0.008, h * 0.26, 41),
      Paint()..color = ink.withValues(alpha: 0.13),
    );
    // Near band: the landmarks that make the city recognisable.
    _paintLandmarks(canvas, size, horizon + h * 0.03);

    _paintWater(canvas, size, horizon + h * 0.045);
  }

  void _paintSky(Canvas canvas, Size size) {
    final rect = Offset.zero & size;
    canvas.drawRect(
      rect,
      Paint()
        ..shader = LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: [skyTop, skyBottom],
          stops: const [0, 0.92],
        ).createShader(rect),
    );
  }

  void _paintSun(Canvas canvas, Size size) {
    final centre = Offset(size.width * 0.80, size.height * 0.26);
    final r = math.min(size.width, size.height) * 0.14;
    canvas.drawCircle(
      centre.translate(-r * 0.42, -r * 0.10),
      r * 1.9,
      Paint()..color = accent.withValues(alpha: 0.05),
    );
    canvas.drawCircle(
      centre,
      r,
      Paint()..color = accent.withValues(alpha: 0.16),
    );
    canvas.drawCircle(
      centre,
      r * 0.62,
      Paint()..color = accent.withValues(alpha: 0.14),
    );
  }

  void _paintWater(Canvas canvas, Size size, double y) {
    final paint = Paint()
      ..color = ink.withValues(alpha: 0.10)
      ..strokeCap = StrokeCap.round;
    for (var i = 0; i < 3; i++) {
      final offset = y + size.height * 0.05 * i;
      if (offset > size.height) break;
      final inset = size.width * (0.08 + i * 0.10);
      canvas.drawRRect(
        RRect.fromLTRBR(
          inset,
          offset,
          size.width - inset,
          offset + 1.6,
          const Radius.circular(2),
        ),
        paint,
      );
    }
  }

  Path _band(Size s, double baseY, double maxH, int seed) {
    final rng = math.Random(seed);
    final path = Path();
    var x = -s.width * 0.05;
    while (x < s.width * 1.05) {
      final bw = s.width * (0.045 + rng.nextDouble() * 0.075);
      final bh = maxH * (0.32 + rng.nextDouble() * 0.68);
      path.addRect(Rect.fromLTWH(x, baseY - bh, bw, bh + 4));
      switch (rng.nextInt(3)) {
        case 0:
          _tent(path, x, baseY - bh, bw, bh * 0.42);
        case 1:
          _onion(path, x + bw / 2, baseY - bh, bw * 0.30);
      }
      x += bw + s.width * (0.004 + rng.nextDouble() * 0.012);
    }
    return path;
  }

  void _paintLandmarks(Canvas canvas, Size size, double baseY) {
    final w = size.width;
    final h = size.height;
    final path = Path();
    final unit = math.min(w * 0.045, h * 0.34);

    switch (variant) {
      case _Variant.nizhny:
        // Kremlin wall with two tent towers, then the domes of the old town.
        path.addRect(Rect.fromLTWH(0, baseY - unit * 0.55, w * 0.46, unit));
        _tent(path, w * 0.10, baseY - unit * 0.55, unit * 0.72, unit * 0.80);
        path.addRect(
          Rect.fromLTWH(
            w * 0.10,
            baseY - unit * 0.55,
            unit * 0.72,
            unit * 0.30,
          ),
        );
        _tent(path, w * 0.30, baseY - unit * 0.55, unit * 0.58, unit * 0.62);
        path.addRect(
          Rect.fromLTWH(
            w * 0.30,
            baseY - unit * 0.55,
            unit * 0.58,
            unit * 0.24,
          ),
        );
        _onion(path, w * 0.60, baseY - unit * 0.30, unit * 0.42);
        path.addRect(
          Rect.fromLTWH(
            w * 0.60 - unit * 0.34,
            baseY - unit * 0.34,
            unit * 0.68,
            unit * 0.36,
          ),
        );
        _onion(path, w * 0.75, baseY - unit * 0.10, unit * 0.30);
        path.addRect(
          Rect.fromLTWH(w * 0.52, baseY - unit * 0.62, w * 0.48, unit),
        );
        break;
      case _Variant.moscow:
        // Kremlin tower with a star, then the onion domes of the square.
        path.addRect(
          Rect.fromLTWH(
            w * 0.06,
            baseY - unit * 1.15,
            unit * 0.70,
            unit * 1.15,
          ),
        );
        _tent(
          path,
          w * 0.06 - unit * 0.05,
          baseY - unit * 1.15,
          unit * 0.80,
          unit * 0.55,
        );
        _star(path, w * 0.06 + unit * 0.35, baseY - unit * 1.78, unit * 0.12);
        for (var i = 0; i < 4; i++) {
          final cx = w * (0.48 + i * 0.115);
          final r = unit * (0.36 - i * 0.03);
          path.addRect(
            Rect.fromLTWH(
              cx - r * 0.8,
              baseY - unit * 0.72,
              r * 1.6,
              unit * 0.72,
            ),
          );
          _onion(path, cx, baseY - unit * 0.72, r);
        }
        path.addRect(
          Rect.fromLTWH(w * 0.44, baseY - unit * 0.52, w * 0.56, unit * 0.52),
        );
        break;
      case _Variant.petersburg:
        // The thin gold spire, a long palace façade, one dome behind.
        _onion(path, w * 0.16, baseY - unit * 0.60, unit * 0.34);
        path.addRect(
          Rect.fromLTWH(
            w * 0.16 - unit * 0.42,
            baseY - unit * 0.60,
            unit * 0.84,
            unit * 0.60,
          ),
        );
        _spire(path, w * 0.38, baseY - unit * 0.55, unit * 0.30, unit * 2.05);
        path.addRect(
          Rect.fromLTWH(
            w * 0.38 - unit * 0.50,
            baseY - unit * 0.55,
            unit,
            unit * 0.55,
          ),
        );
        path.addRect(
          Rect.fromLTWH(w * 0.44, baseY - unit * 0.86, w * 0.56, unit * 0.86),
        );
        for (var i = 0; i < 5; i++) {
          final cx = w * (0.50 + i * 0.10);
          path.addRect(
            Rect.fromLTWH(
              cx - unit * 0.08,
              baseY - unit * 0.96,
              unit * 0.16,
              unit * 0.16,
            ),
          );
        }
        break;
      case _Variant.generic:
        path.addRect(
          Rect.fromLTWH(
            w * 0.12,
            baseY - unit * 0.90,
            unit * 0.60,
            unit * 0.90,
          ),
        );
        path.addRect(
          Rect.fromLTWH(
            w * 0.55,
            baseY - unit * 0.70,
            unit * 0.80,
            unit * 0.70,
          ),
        );
        _tent(path, w * 0.12, baseY - unit * 0.90, unit * 0.60, unit * 0.40);
        break;
    }

    canvas.drawPath(path, Paint()..color = ink.withValues(alpha: 0.30));
    canvas.drawPath(
      path,
      Paint()
        ..color = accent.withValues(alpha: 0.22)
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1,
    );
  }

  static void _tent(Path p, double x, double baseY, double w, double h) {
    p
      ..moveTo(x - 1, baseY)
      ..lineTo(x + w / 2, baseY - h)
      ..lineTo(x + w + 1, baseY)
      ..close();
  }

  static void _onion(Path p, double cx, double baseY, double r) {
    p
      ..moveTo(cx - r, baseY)
      ..cubicTo(
        cx - r,
        baseY - r * 1.30,
        cx - r * 0.52,
        baseY - r * 1.42,
        cx,
        baseY - r * 2.20,
      )
      ..cubicTo(
        cx + r * 0.52,
        baseY - r * 1.42,
        cx + r,
        baseY - r * 1.30,
        cx + r,
        baseY,
      )
      ..close();
  }

  static void _spire(Path p, double cx, double baseY, double w, double h) {
    p
      ..moveTo(cx - w / 2, baseY)
      ..lineTo(cx, baseY - h)
      ..lineTo(cx + w / 2, baseY)
      ..close();
  }

  static void _star(Path p, double cx, double cy, double r) {
    for (var i = 0; i < 10; i++) {
      final angle = -math.pi / 2 + i * math.pi / 5;
      final radius = i.isEven ? r : r * 0.42;
      final point = Offset(
        cx + math.cos(angle) * radius,
        cy + math.sin(angle) * radius,
      );
      if (i == 0) {
        p.moveTo(point.dx, point.dy);
      } else {
        p.lineTo(point.dx, point.dy);
      }
    }
    p.close();
  }

  @override
  bool shouldRepaint(_HorizonPainter old) =>
      old.ink != ink ||
      old.accent != accent ||
      old.skyTop != skyTop ||
      old.skyBottom != skyBottom ||
      old.variant != variant ||
      old.showSun != showSun;
}
