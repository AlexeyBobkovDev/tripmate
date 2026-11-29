import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import '../core/theme/tokens.dart';

/// A hand-drawn winter city by the river: kremlin wall, domes, a ferris wheel
/// and a dashed route. Painted with the app tokens instead of a stock image, so
/// it stays crisp on every screen and never depends on the network.
class CityIllustration extends StatelessWidget {
  const CityIllustration({super.key, this.height = 300});

  final double height;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return SizedBox(
      height: height,
      width: double.infinity,
      child: CustomPaint(painter: _CityPainter(c)),
    );
  }
}

class _CityPainter extends CustomPainter {
  _CityPainter(this.c);

  final TmColors c;

  @override
  void paint(Canvas canvas, Size size) {
    final w = size.width;
    final h = size.height;

    final sky = Paint()
      ..shader = LinearGradient(
        begin: Alignment.topCenter,
        end: Alignment.bottomCenter,
        colors: [c.accentSoft.withValues(alpha: 0.85), c.bg],
      ).createShader(Rect.fromLTWH(0, 0, w, h));
    canvas.drawRect(Rect.fromLTWH(0, 0, w, h), sky);

    _sun(canvas, w, h);
    _farHill(canvas, w, h);
    _river(canvas, w, h);
    _town(canvas, w, h);
    _ferrisWheel(canvas, w, h);
    _route(canvas, w, h);
    _snow(canvas, w, h);
  }

  void _sun(Canvas canvas, double w, double h) {
    final center = Offset(w * 0.78, h * 0.24);
    final radius = w * 0.13;
    canvas.drawCircle(
      center,
      radius * 1.5,
      Paint()..color = c.accent.withValues(alpha: 0.07),
    );
    canvas.drawCircle(
      center,
      radius,
      Paint()..color = c.accent.withValues(alpha: 0.82),
    );
  }

  void _farHill(Canvas canvas, double w, double h) {
    final path = Path()
      ..moveTo(0, h * 0.62)
      ..cubicTo(w * 0.2, h * 0.48, w * 0.36, h * 0.52, w * 0.55, h * 0.6)
      ..cubicTo(w * 0.74, h * 0.68, w * 0.86, h * 0.58, w, h * 0.63)
      ..lineTo(w, h)
      ..lineTo(0, h)
      ..close();
    canvas.drawPath(path, Paint()..color = c.success.withValues(alpha: 0.10));
  }

  void _river(Canvas canvas, double w, double h) {
    final river = Path()
      ..moveTo(0, h * 0.80)
      ..cubicTo(w * 0.25, h * 0.74, w * 0.38, h * 0.86, w * 0.62, h * 0.83)
      ..cubicTo(w * 0.82, h * 0.80, w * 0.9, h * 0.88, w, h * 0.86)
      ..lineTo(w, h)
      ..lineTo(0, h)
      ..close();
    canvas.drawPath(
      river,
      Paint()
        ..shader = LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: [
            c.success.withValues(alpha: 0.20),
            c.success.withValues(alpha: 0.32),
          ],
        ).createShader(Rect.fromLTWH(0, h * 0.74, w, h * 0.26)),
    );

    final glint = Paint()
      ..color = c.surface.withValues(alpha: 0.55)
      ..strokeWidth = 1.4
      ..strokeCap = StrokeCap.round;
    for (var i = 0; i < 3; i++) {
      final y = h * (0.87 + i * 0.035);
      canvas.drawLine(
        Offset(w * 0.12, y),
        Offset(w * (0.32 - i * 0.04), y),
        glint,
      );
      canvas.drawLine(Offset(w * 0.58, y + 4), Offset(w * 0.74, y + 4), glint);
    }
  }

  void _town(Canvas canvas, double w, double h) {
    final ink = Paint()..color = c.ink.withValues(alpha: 0.82);
    final wall = Paint()..color = c.ink.withValues(alpha: 0.78);
    final roof = Paint()..color = c.accent.withValues(alpha: 0.9);
    final windowPaint = Paint()..color = c.surface.withValues(alpha: 0.85);

    final baseY = h * 0.74;
    // Kremlin wall.
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        Rect.fromLTWH(w * 0.10, baseY - h * 0.02, w * 0.44, h * 0.045),
        const Radius.circular(2),
      ),
      wall,
    );
    for (var i = 0; i < 11; i++) {
      canvas.drawRect(
        Rect.fromLTWH(
          w * (0.115 + i * 0.039),
          baseY - h * 0.035,
          w * 0.018,
          h * 0.018,
        ),
        wall,
      );
    }

    // Tower with a tent roof.
    final towerX = w * 0.17;
    canvas.drawRect(
      Rect.fromLTWH(towerX, baseY - h * 0.11, w * 0.055, h * 0.10),
      wall,
    );
    canvas.drawPath(
      Path()
        ..moveTo(towerX - 4, baseY - h * 0.11)
        ..lineTo(towerX + w * 0.0275, baseY - h * 0.175)
        ..lineTo(towerX + w * 0.055 + 4, baseY - h * 0.11)
        ..close(),
      roof,
    );
    canvas.drawRect(
      Rect.fromLTWH(
        towerX + w * 0.018,
        baseY - h * 0.075,
        w * 0.018,
        h * 0.024,
      ),
      windowPaint,
    );

    // Onion-domed church.
    final churchX = w * 0.34;
    canvas.drawRect(
      Rect.fromLTWH(churchX, baseY - h * 0.09, w * 0.075, h * 0.075),
      wall,
    );
    final dome = Path()
      ..moveTo(churchX + w * 0.01, baseY - h * 0.09)
      ..quadraticBezierTo(
        churchX + w * 0.018,
        baseY - h * 0.15,
        churchX + w * 0.0375,
        baseY - h * 0.165,
      )
      ..quadraticBezierTo(
        churchX + w * 0.057,
        baseY - h * 0.15,
        churchX + w * 0.065,
        baseY - h * 0.09,
      )
      ..close();
    canvas.drawPath(dome, roof);
    canvas.drawRect(
      Rect.fromLTWH(churchX + w * 0.036, baseY - h * 0.185, 1.6, h * 0.022),
      ink,
    );

    // Rooftops to the right.
    final houses = [
      (0.55, 0.055, 0.07),
      (0.62, 0.045, 0.055),
      (0.67, 0.07, 0.085),
      (0.75, 0.05, 0.06),
    ];
    for (final house in houses) {
      final x = w * house.$1;
      final width = w * house.$2;
      final height = h * house.$3;
      canvas.drawRect(Rect.fromLTWH(x, baseY - height, width, height), wall);
      canvas.drawPath(
        Path()
          ..moveTo(x - 3, baseY - height)
          ..lineTo(x + width / 2, baseY - height - h * 0.035)
          ..lineTo(x + width + 3, baseY - height)
          ..close(),
        roof,
      );
      canvas.drawRect(
        Rect.fromLTWH(
          x + width * 0.35,
          baseY - height * 0.6,
          width * 0.22,
          height * 0.22,
        ),
        windowPaint,
      );
    }

    // Ground line.
    canvas.drawLine(
      Offset(0, baseY),
      Offset(w, baseY),
      Paint()
        ..color = c.ink.withValues(alpha: 0.18)
        ..strokeWidth = 1,
    );
  }

  void _ferrisWheel(Canvas canvas, double w, double h) {
    final center = Offset(w * 0.86, h * 0.60);
    final radius = w * 0.075;
    final stroke = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.6
      ..color = c.ink.withValues(alpha: 0.62);
    canvas.drawCircle(center, radius, stroke);
    canvas.drawCircle(
      center,
      radius * 0.24,
      Paint()..color = c.accent.withValues(alpha: 0.85),
    );
    for (var i = 0; i < 8; i++) {
      final angle = i * math.pi / 4;
      final end = Offset(
        center.dx + math.cos(angle) * radius,
        center.dy + math.sin(angle) * radius,
      );
      canvas.drawLine(center, end, stroke..strokeWidth = 0.9);
      canvas.drawCircle(
        end,
        2.1,
        Paint()..color = c.accent.withValues(alpha: 0.75),
      );
    }
    canvas.drawLine(
      center.translate(-radius * 0.55, radius * 0.95),
      center,
      stroke..strokeWidth = 1.4,
    );
    canvas.drawLine(
      center.translate(radius * 0.55, radius * 0.95),
      center,
      stroke,
    );
  }

  void _route(Canvas canvas, double w, double h) {
    final path = Path()
      ..moveTo(w * 0.08, h * 0.92)
      ..cubicTo(w * 0.22, h * 0.86, w * 0.30, h * 0.93, w * 0.44, h * 0.88)
      ..cubicTo(w * 0.60, h * 0.82, w * 0.66, h * 0.90, w * 0.80, h * 0.84);
    final dashed = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2.2
      ..strokeCap = StrokeCap.round
      ..color = c.accent.withValues(alpha: 0.9);

    for (final metric in path.computeMetrics()) {
      var distance = 0.0;
      while (distance < metric.length) {
        final next = math.min(distance + 8, metric.length);
        canvas.drawPath(metric.extractPath(distance, next), dashed);
        distance += 14;
      }
    }

    final nodes = [
      Offset(w * 0.08, h * 0.92),
      Offset(w * 0.44, h * 0.88),
      Offset(w * 0.80, h * 0.84),
    ];
    for (var i = 0; i < nodes.length; i++) {
      canvas.drawCircle(nodes[i], 7, Paint()..color = c.surface);
      canvas.drawCircle(
        nodes[i],
        5.2,
        Paint()..color = i == nodes.length - 1 ? c.accent : c.ink,
      );
    }
  }

  void _snow(Canvas canvas, double w, double h) {
    final paint = Paint()..color = c.surface.withValues(alpha: 0.9);
    const points = [
      (0.06, 0.16, 2.2),
      (0.14, 0.30, 1.6),
      (0.26, 0.12, 1.9),
      (0.36, 0.24, 1.4),
      (0.48, 0.10, 2.0),
      (0.56, 0.36, 1.5),
      (0.66, 0.18, 1.7),
      (0.72, 0.44, 1.4),
      (0.9, 0.34, 1.8),
      (0.94, 0.14, 1.5),
    ];
    for (final point in points) {
      canvas.drawCircle(Offset(w * point.$1, h * point.$2), point.$3, paint);
    }
  }

  @override
  bool shouldRepaint(covariant _CityPainter oldDelegate) => oldDelegate.c != c;
}
