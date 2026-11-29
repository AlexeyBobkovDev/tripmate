import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../app_scope.dart';
import '../../core/format.dart';
import '../../core/models/models.dart';
import '../../core/state/app_state.dart';
import '../../core/theme/tokens.dart';
import '../../widgets/city_horizon.dart';
import '../../widgets/ui.dart';
import 'packing_sheet.dart';

class TripDetailScreen extends StatefulWidget {
  const TripDetailScreen({super.key, required this.trip});

  final Trip trip;

  @override
  State<TripDetailScreen> createState() => _TripDetailScreenState();
}

class _TripDetailScreenState extends State<TripDetailScreen> {
  bool _generating = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      AppScope.read(context).loadRoutes(widget.trip.id);
    });
  }

  Future<void> _generate() async {
    final state = AppScope.read(context);
    final messenger = ScaffoldMessenger.of(context);
    final existing = state.routeState(widget.trip.id).plans;
    if (existing.isNotEmpty) {
      final replace = await showDialog<bool>(
        context: context,
        builder: (dialogContext) => AlertDialog(
          title: const Text('Пересобрать план?'),
          content: const Text(
            'TripMate попросит планировщик заново упорядочить день. Текущий план останется на сервере.',
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(dialogContext).pop(false),
              child: const Text('Оставить'),
            ),
            FilledButton(
              onPressed: () => Navigator.of(dialogContext).pop(true),
              child: const Text('Пересобрать'),
            ),
          ],
        ),
      );
      if (replace != true) return;
    }
    setState(() => _generating = true);
    try {
      await state.generateRoute(widget.trip);
      if (!mounted) return;
      messenger.showSnackBar(const SnackBar(content: Text('План готов.')));
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text('$e')));
    } finally {
      if (mounted) setState(() => _generating = false);
    }
  }

  Future<void> _share(RoutePlan? plan) async {
    final trip = widget.trip;
    final buffer = StringBuffer()
      ..writeln('${trip.name} — ${cityDisplayName(trip.planningArea)}')
      ..writeln(formatDateRange(trip.startDate, trip.endDate))
      ..writeln();
    if (plan != null) {
      for (final day in plan.days) {
        buffer.writeln('День ${day.dayNumber} · ${formatShortDate(day.date)}');
        for (final stop in day.stops) {
          buffer.writeln(
            '  ${formatClock(stop.arrival)}  ${stop.name} (${durationLabel(stop.visitDurationMinutes)})',
          );
        }
        buffer.writeln();
      }
    } else {
      buffer.writeln(
        'Маршрута пока нет — откройте TripMate, чтобы его собрать.',
      );
    }
    buffer.writeln('Спланировано в TripMate');
    await Clipboard.setData(ClipboardData(text: buffer.toString()));
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('План скопирован. Отправьте его друзьям.')),
    );
  }

  Future<void> _delete() async {
    final state = AppScope.read(context);
    final confirm = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('Удалить поездку?'),
        content: const Text(
          'Поездка и её маршруты удалятся с сервера. Отменить это нельзя.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Оставить'),
          ),
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            style: TextButton.styleFrom(
              foregroundColor: Theme.of(dialogContext).colorScheme.error,
            ),
            child: const Text('Удалить'),
          ),
        ],
      ),
    );
    if (confirm != true) return;
    try {
      await state.deleteTrip(widget.trip);
      if (!mounted) return;
      Navigator.of(context).pop();
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('$e')));
    }
  }

  @override
  Widget build(BuildContext context) {
    final state = AppScope.of(context);
    final route = state.routeState(widget.trip.id);
    final plan = route.latest;
    final trip = widget.trip;

    return Scaffold(
      appBar: AppBar(
        leading: IconButton(
          tooltip: 'Назад',
          icon: const Icon(Icons.arrow_back_rounded),
          onPressed: () => Navigator.of(context).maybePop(),
        ),
        title: const TmEyebrow('План поездки'),
        actions: [
          IconButton(
            tooltip: 'Поделиться планом',
            icon: const Icon(Icons.ios_share_rounded, size: 20),
            onPressed: () => _share(plan),
          ),
          PopupMenuButton<String>(
            tooltip: 'Ещё',
            icon: const Icon(Icons.more_horiz_rounded),
            onSelected: (value) {
              if (value == 'delete') _delete();
              if (value == 'rebuild') _generate();
            },
            itemBuilder: (context) => const [
              PopupMenuItem(value: 'rebuild', child: Text('Пересобрать план')),
              PopupMenuItem(value: 'delete', child: Text('Удалить поездку')),
            ],
          ),
        ],
      ),
      body: SafeArea(
        top: false,
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 680),
            child: CustomScrollView(
              slivers: [
                SliverPadding(
                  padding: const EdgeInsets.fromLTRB(
                    TmSpace.page,
                    TmSpace.x2,
                    TmSpace.page,
                    0,
                  ),
                  sliver: SliverList.list(
                    children: [
                      _TripHero(trip: trip),
                      const SizedBox(height: TmSpace.x5),
                      _StatsStrip(trip: trip, plan: plan),
                      const SizedBox(height: TmSpace.x4),
                      PackingCard(trip: trip),
                      const SizedBox(height: TmSpace.x6),
                      if (route.status == RouteLoadStatus.error &&
                          route.error != null)
                        Padding(
                          padding: const EdgeInsets.only(bottom: TmSpace.x4),
                          child: TmErrorBanner(
                            message: route.error!,
                            onRetry: () =>
                                state.loadRoutes(trip.id, force: true),
                          ),
                        ),
                      if (route.plans.isEmpty &&
                          route.status == RouteLoadStatus.loading)
                        const _RouteSkeleton()
                      else if (route.plans.isEmpty)
                        _NoRouteCard(
                          generating: _generating,
                          onGenerate: _generate,
                        )
                      else if (plan case final current?) ...[
                        _RouteHeader(
                          plan: current,
                          generating: _generating,
                          stale: current.tripVersion < trip.version,
                          onRebuild: _generate,
                        ),
                        const SizedBox(height: TmSpace.x4),
                        for (final day in current.days) ...[
                          _DaySection(
                            day: day,
                            onStopTap: (stop) => _showStop(context, stop, day),
                          ),
                          const SizedBox(height: TmSpace.x5),
                        ],
                        Row(
                          children: [
                            Expanded(
                              child: OutlinedButton.icon(
                                onPressed: () => _share(plan),
                                icon: const Icon(
                                  Icons.ios_share_rounded,
                                  size: 17,
                                ),
                                label: const Text('Поделиться планом'),
                              ),
                            ),
                          ],
                        ),
                      ],
                      const SizedBox(height: TmSpace.x10),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  void _showStop(BuildContext context, RouteStop stop, RouteDayPlan day) {
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (sheetContext) => _StopSheet(stop: stop, day: day),
    );
  }
}

/// The opening spread of a trip: the destination on its horizon, the name in
/// the display serif, the dates underneath. It is the same postcard the home
/// view shows, so opening a trip flies the city up into place.
class _TripHero extends StatelessWidget {
  const _TripHero({required this.trip});

  final Trip trip;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final theme = Theme.of(context);
    final days = trip.daysUntilStart;
    final status = trip.isActive
        ? 'Идёт сейчас'
        : days != null
        ? daysUntilLabel(days)
        : 'Поездка прошла';

    return TmCard(
      padding: EdgeInsets.zero,
      radius: TmRadius.md,
      shadow: true,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(TmRadius.md),
        child: SizedBox(
          height: 214,
          child: Stack(
            fit: StackFit.expand,
            children: [
              Hero(
                tag: 'trip-art-${trip.id}',
                child: CityHorizon(city: trip.planningArea),
              ),
              DecoratedBox(
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    begin: Alignment.topCenter,
                    end: Alignment.bottomCenter,
                    colors: [
                      c.surface,
                      c.surface,
                      c.surface.withValues(alpha: 0.80),
                      c.surface.withValues(alpha: 0),
                    ],
                    stops: const [0, 0.40, 0.62, 0.90],
                  ),
                ),
              ),
              Padding(
                padding: const EdgeInsets.all(TmSpace.x5),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            '${cityDisplayName(trip.planningArea)} · ${daysLabel(trip.dayCount)}',
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: theme.textTheme.labelSmall?.copyWith(
                              color: c.accentDeep,
                              letterSpacing: 1.1,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                        const SizedBox(width: TmSpace.x2),
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 10,
                            vertical: 4,
                          ),
                          decoration: BoxDecoration(
                            color: c.accentSoft,
                            borderRadius: BorderRadius.circular(TmRadius.pill),
                          ),
                          child: Text(
                            status,
                            style: theme.textTheme.labelSmall?.copyWith(
                              color: c.accentDeep,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: TmSpace.x2),
                    Text(
                      trip.name,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: theme.textTheme.displayMedium?.copyWith(
                        height: 1.08,
                      ),
                    ),
                    const SizedBox(height: 2),
                    Row(
                      children: [
                        Icon(
                          Icons.calendar_month_rounded,
                          size: 15,
                          color: c.muted,
                        ),
                        const SizedBox(width: 5),
                        Flexible(
                          child: Text(
                            formatDateRange(trip.startDate, trip.endDate),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: theme.textTheme.bodySmall,
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _StatsStrip extends StatelessWidget {
  const _StatsStrip({required this.trip, required this.plan});

  final Trip trip;
  final RoutePlan? plan;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final stops = plan?.stopCount;
    final walking = plan?.days.fold<int>(
      0,
      (sum, day) => sum + day.totalDistanceMeters,
    );
    return Container(
      decoration: BoxDecoration(
        color: c.sunken,
        borderRadius: BorderRadius.circular(TmRadius.md),
        border: Border.all(color: c.border),
      ),
      padding: const EdgeInsets.symmetric(vertical: TmSpace.x4),
      child: Row(
        children: [
          _Stat(
            value: '${trip.dayCount}',
            label: russianPlural(trip.dayCount, 'день', 'дня', 'дней'),
            first: true,
          ),
          _Stat(
            value: stops == null ? '—' : '$stops',
            label: stops == null
                ? 'мест'
                : russianPlural(stops, 'место', 'места', 'мест'),
          ),
          _Stat(
            value: walking == null
                ? '—'
                : '${(walking / 1000).toStringAsFixed(1)} км',
            label: 'пешком',
          ),
          _Stat(value: trip.budget.formatted, label: 'бюджет', last: true),
        ],
      ),
    );
  }
}

class _Stat extends StatelessWidget {
  const _Stat({
    required this.value,
    required this.label,
    this.first = false,
    this.last = false,
  });

  final String value;
  final String label;
  final bool first;
  final bool last;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Expanded(
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: TmSpace.x2),
        decoration: BoxDecoration(
          border: Border(
            left: first ? BorderSide.none : BorderSide(color: c.border),
            right: last ? BorderSide.none : BorderSide.none,
          ),
        ),
        child: Column(
          children: [
            FittedBox(
              fit: BoxFit.scaleDown,
              child: Text(
                value,
                maxLines: 1,
                style: TextStyle(
                  fontFamily: TmFonts.display,
                  fontSize: 21,
                  height: 1.15,
                  fontWeight: FontWeight.w600,
                  color: c.ink,
                  fontFeatures: const [FontFeature.tabularFigures()],
                ),
              ),
            ),
            const SizedBox(height: 2),
            Text(
              label,
              style: Theme.of(context).textTheme.labelSmall
                  ?.copyWith(color: c.muted, letterSpacing: 0.6),
            ),
          ],
        ),
      ),
    );
  }
}

class _RouteHeader extends StatelessWidget {
  const _RouteHeader({
    required this.plan,
    required this.generating,
    required this.onRebuild,
    this.stale = false,
  });

  final RoutePlan plan;
  final bool generating;
  final VoidCallback onRebuild;

  /// The trip changed after this plan was built, so its hours may be off.
  final bool stale;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.center,
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('План', style: Theme.of(context).textTheme.headlineMedium),
              const SizedBox(height: 2),
              Text(
                '${plan.stopCount} ${russianPlural(plan.stopCount, 'место', 'места', 'мест')} на ${plan.days.length} ${russianPlural(plan.days.length, 'день', 'дня', 'дней')} · v${plan.version}',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              if (stale) ...[
                const SizedBox(height: TmSpace.x2),
                Semantics(
                  label: 'План устарел, поездка изменилась',
                  child: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: TmSpace.x2,
                      vertical: 2,
                    ),
                    decoration: BoxDecoration(
                      color: c.accentSoft,
                      borderRadius: BorderRadius.circular(TmRadius.pill),
                    ),
                    child: Text(
                      'План устарел',
                      style: Theme.of(context).textTheme.labelSmall?.copyWith(
                        color: c.accentDeep,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                ),
              ],
            ],
          ),
        ),
        TextButton.icon(
          onPressed: generating ? null : onRebuild,
          icon: generating
              ? const SizedBox(
                  width: 14,
                  height: 14,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : Icon(Icons.refresh_rounded, size: 17, color: c.accentDeep),
          label: Text(
            generating ? 'Собираем…' : (stale ? 'Обновить' : 'Пересобрать'),
          ),
        ),
      ],
    );
  }
}

class _NoRouteCard extends StatelessWidget {
  const _NoRouteCard({required this.generating, required this.onGenerate});

  final bool generating;
  final VoidCallback onGenerate;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return TmCard(
      padding: const EdgeInsets.all(TmSpace.x6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              TmIconTile(icon: Icons.auto_awesome_rounded),
              const SizedBox(width: TmSpace.x3),
              Expanded(
                child: Text(
                  'План ещё не собран',
                  style: Theme.of(context).textTheme.headlineSmall,
                ),
              ),
            ],
          ),
          const SizedBox(height: TmSpace.x3),
          Text(
            'TripMate расставит места по часам работы и расстоянию пешком, а затем впишет их между приёмами пищи.',
            style: Theme.of(context).textTheme.bodyMedium
                ?.copyWith(color: c.muted),
          ),
          const SizedBox(height: TmSpace.x5),
          SizedBox(
            width: double.infinity,
            child: FilledButton.icon(
              onPressed: generating ? null : onGenerate,
              icon: generating
                  ? const TmSpinner(size: 16)
                  : const Icon(Icons.route_rounded, size: 18),
              label: Text(
                generating ? 'Собираем ваши дни…' : 'Собрать маршрут',
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _RouteSkeleton extends StatelessWidget {
  const _RouteSkeleton();

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            const TmSkeleton(width: 110, height: 28),
            const Spacer(),
            Text(
              'Расставляем места…',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),
        const SizedBox(height: TmSpace.x4),
        for (var i = 0; i < 3; i++)
          Padding(
            padding: const EdgeInsets.only(bottom: TmSpace.x3),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const TmSkeleton(width: 44, height: 14),
                const SizedBox(width: TmSpace.x3),
                const TmSkeleton(width: 14, height: 14, radius: 7),
                const SizedBox(width: TmSpace.x3),
                Expanded(child: TmSkeleton(height: 86, radius: TmRadius.md)),
              ],
            ),
          ),
      ],
    );
  }
}

class _DaySection extends StatelessWidget {
  const _DaySection({required this.day, required this.onStopTap});

  final RouteDayPlan day;
  final ValueChanged<RouteStop> onStopTap;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final isToday = DateUtils.isSameDay(day.date, DateTime.now());
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Container(
              width: 42,
              height: 42,
              alignment: Alignment.center,
              decoration: BoxDecoration(
                color: c.accent,
                borderRadius: BorderRadius.circular(14),
              ),
              child: Text(
                '${day.dayNumber}',
                style: TextStyle(
                  fontFamily: TmFonts.display,
                  fontSize: 20,
                  fontWeight: FontWeight.w600,
                  color: c.onAccent,
                ),
              ),
            ),
            const SizedBox(width: TmSpace.x3),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'День ${day.dayNumber} · ${weekdayName(day.date)}',
                    style: Theme.of(context).textTheme.headlineSmall,
                  ),
                  Text(
                    '${day.date.day} ${monthName(day.date)} · ${durationLabel(day.totalMinutes)} в пути',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ],
              ),
            ),
            if (isToday)
              const TmTag(
                label: 'Сегодня',
                selected: true,
                icon: Icons.place_rounded,
              ),
          ],
        ),
        const SizedBox(height: TmSpace.x4),
        if (day.stops.isEmpty)
          Padding(
            padding: const EdgeInsets.only(left: 54),
            child: Text(
              'Свободный день. Здесь пока ничего не запланировано.',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          )
        else
          for (var i = 0; i < day.stops.length; i++)
            _StopTile(
              stop: day.stops[i],
              leg: day.legAfter(day.stops[i]),
              isLast: i == day.stops.length - 1,
              onTap: () => onStopTap(day.stops[i]),
            ),
      ],
    );
  }
}

class _StopTile extends StatelessWidget {
  const _StopTile({
    required this.stop,
    required this.leg,
    required this.isLast,
    required this.onTap,
  });

  final RouteStop stop;
  final RouteLeg? leg;
  final bool isLast;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(
            width: 48,
            child: Padding(
              padding: const EdgeInsets.only(top: 12),
              child: Text(
                formatClock(stop.arrival),
                textAlign: TextAlign.right,
                style: Theme.of(context).textTheme.titleSmall?.copyWith(
                  fontFeatures: const [FontFeature.tabularFigures()],
                ),
              ),
            ),
          ),
          const SizedBox(width: TmSpace.x3),
          SizedBox(
            width: 16,
            child: Column(
              children: [
                Container(
                  width: 12,
                  height: 12,
                  margin: const EdgeInsets.only(top: 16),
                  decoration: BoxDecoration(
                    color: c.accent,
                    shape: BoxShape.circle,
                    border: Border.all(color: c.bg, width: 2),
                    boxShadow: [
                      BoxShadow(
                        color: c.accent.withValues(alpha: 0.25),
                        blurRadius: 0,
                        spreadRadius: 4,
                      ),
                    ],
                  ),
                ),
                if (!isLast)
                  Expanded(
                    child: Container(
                      width: 1.5,
                      margin: const EdgeInsets.symmetric(vertical: 4),
                      color: c.border,
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(width: TmSpace.x3),
          Expanded(
            child: Padding(
              padding: const EdgeInsets.only(bottom: TmSpace.x2),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  TmCard(
                    onTap: onTap,
                    padding: const EdgeInsets.all(TmSpace.x4),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Expanded(
                              child: Text(
                                stop.name,
                                style: Theme.of(context).textTheme.titleMedium,
                              ),
                            ),
                            const SizedBox(width: TmSpace.x2),
                            Text(
                              durationLabel(stop.visitDurationMinutes),
                              style: Theme.of(context).textTheme.bodySmall
                                  ?.copyWith(color: c.muted),
                            ),
                          ],
                        ),
                        if (stop.description.trim().isNotEmpty) ...[
                          const SizedBox(height: TmSpace.x1),
                          Text(
                            stop.description,
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: Theme.of(context).textTheme.bodySmall
                                ?.copyWith(color: c.muted),
                          ),
                        ],
                        const SizedBox(height: TmSpace.x3),
                        Wrap(
                          spacing: 6,
                          runSpacing: 6,
                          children: [
                            for (final category in stop.categories.take(2))
                              _StopChip(label: categoryLabel(category)),
                            if (stop.openingHours.isNotEmpty)
                              _StopChip(
                                label: stop.openingHours.first.label,
                                icon: Icons.schedule_rounded,
                              ),
                          ],
                        ),
                      ],
                    ),
                  ),
                  if (leg != null && !isLast)
                    Padding(
                      padding: const EdgeInsets.fromLTRB(
                        TmSpace.x1,
                        TmSpace.x2,
                        TmSpace.x1,
                        TmSpace.x1,
                      ),
                      child: Row(
                        children: [
                          Icon(
                            leg!.travelMode == 'walking'
                                ? Icons.directions_walk_rounded
                                : Icons.directions_transit_rounded,
                            size: 14,
                            color: c.faint,
                          ),
                          const SizedBox(width: 5),
                          Flexible(
                            child: Text(
                              leg!.label,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: Theme.of(context).textTheme.bodySmall
                                  ?.copyWith(color: c.faint, fontSize: 12),
                            ),
                          ),
                        ],
                      ),
                    ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _StopChip extends StatelessWidget {
  const _StopChip({required this.label, this.icon});

  final String label;
  final IconData? icon;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      decoration: BoxDecoration(
        color: c.sunken.withValues(alpha: 0.7),
        borderRadius: BorderRadius.circular(TmRadius.pill),
        border: Border.all(color: c.border),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (icon != null) ...[
            Icon(icon, size: 11, color: c.muted),
            const SizedBox(width: 3),
          ],
          Text(
            label,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.bodySmall
                ?.copyWith(fontSize: 11.5, color: c.muted),
          ),
        ],
      ),
    );
  }
}

class _StopSheet extends StatelessWidget {
  const _StopSheet({required this.stop, required this.day});

  final RouteStop stop;
  final RouteDayPlan day;

  Future<void> _openMap() async {
    final uri = Uri.parse(
      'https://www.google.com/maps/search/?api=1&query=${stop.coordinates.latitude},${stop.coordinates.longitude}',
    );
    await launchUrl(uri, mode: LaunchMode.externalApplication);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return SingleChildScrollView(
      padding: const EdgeInsets.fromLTRB(
        TmSpace.page,
        TmSpace.x2,
        TmSpace.page,
        TmSpace.x8,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          TmEyebrow(
            'День ${day.dayNumber} · ${formatShortDate(day.date)} · ${formatClock(stop.arrival)}',
          ),
          const SizedBox(height: TmSpace.x2),
          Text(stop.name, style: Theme.of(context).textTheme.headlineLarge),
          const SizedBox(height: TmSpace.x2),
          if (stop.address.trim().isNotEmpty)
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(Icons.place_outlined, size: 16, color: c.muted),
                const SizedBox(width: 4),
                Expanded(
                  child: Text(
                    stop.address,
                    style: Theme.of(context).textTheme.bodyMedium
                        ?.copyWith(color: c.muted),
                  ),
                ),
              ],
            ),
          const SizedBox(height: TmSpace.x4),
          if (stop.description.trim().isNotEmpty)
            Text(
              stop.description,
              style: Theme.of(context).textTheme.bodyLarge,
            ),
          const SizedBox(height: TmSpace.x5),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final category in stop.categories)
                _StopChip(label: categoryLabel(category)),
              for (final interest in stop.interests)
                _StopChip(label: interestLabel(interest)),
            ],
          ),
          const SizedBox(height: TmSpace.x5),
          TmCard(
            padding: const EdgeInsets.all(TmSpace.x4),
            child: Column(
              children: [
                _SheetRow(
                  icon: Icons.schedule_rounded,
                  label: 'Время здесь',
                  value: durationLabel(stop.visitDurationMinutes),
                ),
                const SizedBox(height: TmSpace.x3),
                _SheetRow(
                  icon: Icons.login_rounded,
                  label: 'Прибытие',
                  value: formatClock(stop.arrival),
                ),
                const SizedBox(height: TmSpace.x3),
                _SheetRow(
                  icon: Icons.logout_rounded,
                  label: 'Уход',
                  value: formatClock(stop.departure),
                ),
                if (stop.openingHours.isNotEmpty) ...[
                  const SizedBox(height: TmSpace.x3),
                  _SheetRow(
                    icon: Icons.lock_clock_rounded,
                    label: 'Сегодня открыто',
                    value: stop.openingHours.first.label,
                  ),
                ],
                if (stop.phone != null) ...[
                  const SizedBox(height: TmSpace.x3),
                  _SheetRow(
                    icon: Icons.phone_outlined,
                    label: 'Телефон',
                    value: stop.phone!,
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(height: TmSpace.x5),
          Row(
            children: [
              Expanded(
                child: FilledButton.icon(
                  onPressed: _openMap,
                  icon: const Icon(Icons.map_outlined, size: 18),
                  label: const Text('Открыть на карте'),
                ),
              ),
              if (stop.websiteUrl != null) ...[
                const SizedBox(width: TmSpace.x3),
                Expanded(
                  child: OutlinedButton(
                    onPressed: () => launchUrl(
                      Uri.parse(stop.websiteUrl!),
                      mode: LaunchMode.externalApplication,
                    ),
                    child: const Text('Сайт'),
                  ),
                ),
              ],
            ],
          ),
          const SizedBox(height: TmSpace.x3),
          Text(
            'Время показано в часовом поясе вашего телефона.',
            style: Theme.of(context).textTheme.bodySmall
                ?.copyWith(color: c.faint),
          ),
        ],
      ),
    );
  }
}

class _SheetRow extends StatelessWidget {
  const _SheetRow({
    required this.icon,
    required this.label,
    required this.value,
  });

  final IconData icon;
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Row(
      children: [
        Icon(icon, size: 17, color: c.accentDeep),
        const SizedBox(width: TmSpace.x3),
        Text(label, style: Theme.of(context).textTheme.bodySmall),
        const Spacer(),
        Text(value, style: Theme.of(context).textTheme.titleSmall),
      ],
    );
  }
}
