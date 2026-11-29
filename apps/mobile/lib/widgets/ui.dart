import 'package:material_ui/material_ui.dart';

import '../core/theme/tokens.dart';

bool prefersReducedMotion(BuildContext context) =>
    MediaQuery.maybeDisableAnimationsOf(context) ?? false;

class TmEyebrow extends StatelessWidget {
  const TmEyebrow(this.text, {super.key, this.color, this.maxLines = 1});

  final String text;
  final Color? color;
  final int maxLines;

  @override
  Widget build(BuildContext context) {
    return Text(
      text.toUpperCase(),
      maxLines: maxLines,
      overflow: TextOverflow.ellipsis,
      style: Theme.of(context).textTheme.labelSmall
          ?.copyWith(color: color ?? context.colors.muted, letterSpacing: 1.3),
    );
  }
}

class TmCard extends StatelessWidget {
  const TmCard({
    super.key,
    required this.child,
    this.padding = const EdgeInsets.all(TmSpace.x5),
    this.color,
    this.radius = TmRadius.md,
    this.onTap,
    this.border = true,
    this.shadow = false,
    this.semanticLabel,
  });

  final Widget child;
  final EdgeInsetsGeometry padding;
  final Color? color;
  final double radius;
  final VoidCallback? onTap;
  final bool border;
  final bool shadow;
  final String? semanticLabel;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final radiusValue = BorderRadius.circular(radius);
    final content = Padding(padding: padding, child: child);
    final decorated = DecoratedBox(
      decoration: BoxDecoration(
        color: color ?? c.surface,
        borderRadius: radiusValue,
        border: border ? Border.all(color: c.border) : null,
        boxShadow: shadow ? TmShadows.soft(c) : null,
      ),
      child: content,
    );
    if (onTap == null) return decorated;
    return Semantics(
      button: true,
      container: true,
      label: semanticLabel,
      child: Material(
        color: Colors.transparent,
        borderRadius: radiusValue,
        clipBehavior: Clip.antiAlias,
        child: InkWell(onTap: onTap, child: decorated),
      ),
    );
  }
}

class TmTag extends StatelessWidget {
  const TmTag({
    super.key,
    required this.label,
    this.selected = false,
    this.onTap,
    this.icon,
  });

  final String label;
  final bool selected;
  final VoidCallback? onTap;
  final IconData? icon;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final text = Theme.of(context).textTheme.labelMedium?.copyWith(
      color: selected ? c.accentDeep : c.muted,
      fontWeight: selected ? FontWeight.w600 : FontWeight.w500,
      height: 1.35,
    );
    final content = Padding(
      padding: const EdgeInsets.symmetric(horizontal: TmSpace.x3, vertical: 7),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (icon != null) ...[
            Icon(icon, size: 14, color: selected ? c.accentDeep : c.muted),
            const SizedBox(width: 5),
          ],
          Text(label, style: text),
        ],
      ),
    );
    return Material(
      color: selected ? c.accentSoft : c.surface,
      borderRadius: BorderRadius.circular(TmRadius.pill),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(TmRadius.pill),
        child: Container(
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(TmRadius.pill),
            border: Border.all(
              color: selected ? c.accent.withValues(alpha: 0.45) : c.border,
            ),
          ),
          child: content,
        ),
      ),
    );
  }
}

class TmSectionLabel extends StatelessWidget {
  const TmSectionLabel(this.text, {super.key, this.trailing});

  final String text;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: TmSpace.x3),
      child: Row(
        children: [
          Expanded(child: TmEyebrow(text)),
          ?trailing,
        ],
      ),
    );
  }
}

class TmSectionTitle extends StatelessWidget {
  const TmSectionTitle(this.text, {super.key, this.subtitle, this.trailing});

  final String text;
  final String? subtitle;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(text, style: Theme.of(context).textTheme.headlineSmall),
              if (subtitle != null) ...[
                const SizedBox(height: TmSpace.x1),
                Text(subtitle!, style: Theme.of(context).textTheme.bodySmall),
              ],
            ],
          ),
        ),
        ?trailing,
      ],
    );
  }
}

class TmErrorBanner extends StatelessWidget {
  const TmErrorBanner({
    super.key,
    required this.message,
    this.onRetry,
    this.retryLabel = 'Повторить',
  });

  final String message;
  final VoidCallback? onRetry;
  final String retryLabel;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.all(TmSpace.x4),
      decoration: BoxDecoration(
        color: c.accentSoft,
        borderRadius: BorderRadius.circular(TmRadius.sm),
        border: Border.all(color: c.accent.withValues(alpha: 0.35)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(
            Icons.wifi_tethering_error_rounded,
            size: 20,
            color: c.accentDeep,
          ),
          const SizedBox(width: TmSpace.x3),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  message,
                  style: Theme.of(context).textTheme.bodySmall
                      ?.copyWith(color: c.ink),
                ),
                if (onRetry != null) ...[
                  const SizedBox(height: TmSpace.x2),
                  TextButton(
                    onPressed: onRetry,
                    style: TextButton.styleFrom(
                      padding: EdgeInsets.zero,
                      minimumSize: const Size(44, 44),
                      alignment: Alignment.centerLeft,
                    ),
                    child: Text(retryLabel),
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class TmEmptyState extends StatelessWidget {
  const TmEmptyState({
    super.key,
    required this.title,
    required this.message,
    required this.icon,
    this.actionLabel,
    this.onAction,
  });

  final String title;
  final String message;
  final IconData icon;
  final String? actionLabel;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return TmCard(
      padding: const EdgeInsets.fromLTRB(
        TmSpace.x6,
        TmSpace.x8,
        TmSpace.x6,
        TmSpace.x6,
      ),
      child: Column(
        children: [
          Container(
            width: 64,
            height: 64,
            decoration: BoxDecoration(
              color: c.accentSoft,
              shape: BoxShape.circle,
            ),
            child: Icon(icon, size: 28, color: c.accentDeep),
          ),
          const SizedBox(height: TmSpace.x5),
          Text(
            title,
            textAlign: TextAlign.center,
            style: Theme.of(context).textTheme.headlineSmall,
          ),
          const SizedBox(height: TmSpace.x2),
          Text(
            message,
            textAlign: TextAlign.center,
            style: Theme.of(context).textTheme.bodyMedium
                ?.copyWith(color: c.muted),
          ),
          if (actionLabel != null && onAction != null) ...[
            const SizedBox(height: TmSpace.x6),
            FilledButton(onPressed: onAction, child: Text(actionLabel!)),
          ],
        ],
      ),
    );
  }
}

class TmAvatar extends StatelessWidget {
  const TmAvatar({super.key, required this.initials, this.size = 44});

  final String initials;
  final double size;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: c.accentSoft,
        shape: BoxShape.circle,
        border: Border.all(color: c.accent.withValues(alpha: 0.25)),
      ),
      child: Text(
        initials,
        style: TextStyle(
          fontFamily: TmFonts.display,
          fontSize: size * 0.38,
          fontWeight: FontWeight.w600,
          color: c.accentDeep,
        ),
      ),
    );
  }
}

class TmIconTile extends StatelessWidget {
  const TmIconTile({super.key, required this.icon, this.tint});

  final IconData icon;
  final Color? tint;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      width: 40,
      height: 40,
      decoration: BoxDecoration(
        color: (tint ?? c.accentSoft).withValues(alpha: 0.7),
        borderRadius: BorderRadius.circular(TmRadius.sm),
      ),
      child: Icon(icon, size: 20, color: tint == null ? c.accentDeep : c.ink),
    );
  }
}

class TmSkeleton extends StatefulWidget {
  const TmSkeleton({
    super.key,
    required this.height,
    this.width = double.infinity,
    this.radius = TmRadius.sm,
  });

  final double height;
  final double width;
  final double radius;

  @override
  State<TmSkeleton> createState() => _TmSkeletonState();
}

class _TmSkeletonState extends State<TmSkeleton>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 900),
  );

  @override
  void initState() {
    super.initState();
    _controller.repeat(reverse: true);
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final reduce = prefersReducedMotion(context);
    final child = Container(
      width: widget.width,
      height: widget.height,
      decoration: BoxDecoration(
        color: c.sunken,
        borderRadius: BorderRadius.circular(widget.radius),
      ),
    );
    if (reduce) return child;
    return AnimatedBuilder(
      animation: _controller,
      builder: (context, child) =>
          Opacity(opacity: 0.55 + _controller.value * 0.35, child: child),
      child: child,
    );
  }
}

class TmSpinner extends StatelessWidget {
  const TmSpinner({super.key, this.size = 18, this.color});

  final double size;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: size,
      height: size,
      child: CircularProgressIndicator(
        strokeWidth: 2.2,
        color: color ?? context.colors.onAccent,
      ),
    );
  }
}

/// A calm cross-fade route. Shared elements (the trip postcard) still fly,
/// but the incoming page never slides sideways — the app reads as pages of one
/// journal rather than a stack of screens.
Route<T> tmPageRoute<T>(Widget page) {
  return PageRouteBuilder<T>(
    transitionDuration: TmDuration.slow,
    reverseTransitionDuration: TmDuration.base,
    pageBuilder: (context, animation, secondaryAnimation) => page,
    transitionsBuilder: (context, animation, secondaryAnimation, child) {
      if (prefersReducedMotion(context)) return child;
      return FadeTransition(
        opacity: CurvedAnimation(
          parent: animation,
          curve: Curves.easeOutCubic,
          reverseCurve: Curves.easeInCubic,
        ),
        child: child,
      );
    },
  );
}

/// A one-shot entrance: the child fades and rises into place, staggered by
/// [index]. It costs nothing after the first frame — no ticker, no controller —
/// and it disappears entirely when the system asks for reduced motion.
class TmAppear extends StatelessWidget {
  const TmAppear({
    super.key,
    required this.child,
    this.index = 0,
    this.rise = 12,
  });

  final Widget child;
  final int index;
  final double rise;

  @override
  Widget build(BuildContext context) {
    if (prefersReducedMotion(context)) return child;
    final step = Duration(milliseconds: 55 * (index.clamp(0, 8)));
    final total = TmDuration.slow + step;
    final start = step.inMilliseconds / total.inMilliseconds;
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: 0, end: 1),
      duration: total,
      curve: Interval(start, 1, curve: Curves.easeOutCubic),
      builder: (context, value, child) => Opacity(
        opacity: value,
        child: Transform.translate(
          offset: Offset(0, rise * (1 - value)),
          child: child,
        ),
      ),
      // One transparent layer per entrance: the content is rasterised once and
      // only the fade/translate composite changes per frame.
      child: RepaintBoundary(child: child),
    );
  }
}

class TmDivider extends StatelessWidget {
  const TmDivider({super.key, this.indent = 0});

  final double indent;

  @override
  Widget build(BuildContext context) {
    return Divider(height: 1, indent: indent, endIndent: indent);
  }
}
