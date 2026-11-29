import 'package:material_ui/material_ui.dart';

import '../../app_scope.dart';
import '../../core/format.dart';
import '../../core/models/models.dart';
import '../../core/theme/tokens.dart';
import '../../widgets/city_horizon.dart';
import '../../widgets/ui.dart';
import '../trip_detail/packing_sheet.dart';
import '../trip_detail/trip_detail_screen.dart';

class TripsScreen extends StatelessWidget {
  const TripsScreen({
    super.key,
    required this.onCreateTrip,
    required this.onOpenProfile,
  });

  final VoidCallback onCreateTrip;
  final VoidCallback onOpenProfile;

  @override
  Widget build(BuildContext context) {
    final state = AppScope.of(context);
    final c = context.colors;
    final trips = state.trips;
    final upcoming = trips.where((t) => !t.isPast).toList(growable: false);
    final past = trips.where((t) => t.isPast).toList(growable: false);
    final next = upcoming.isEmpty ? null : upcoming.first;
    final others = upcoming.length <= 1 ? const <Trip>[] : upcoming.sublist(1);
    final now = DateTime.now();
    final hour = now.hour;
    final greeting = hour < 12
        ? 'Доброе утро'
        : hour < 18
        ? 'Добрый день'
        : 'Добрый вечер';
    final firstName = state.user?.name.trim();

    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: RefreshIndicator(
          color: c.accent,
          backgroundColor: c.surface,
          onRefresh: state.refreshTrips,
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 680),
              child: CustomScrollView(
                physics: const AlwaysScrollableScrollPhysics(),
                slivers: [
                  SliverPadding(
                    padding: const EdgeInsets.fromLTRB(
                      TmSpace.page,
                      TmSpace.x4,
                      TmSpace.page,
                      0,
                    ),
                    sliver: SliverToBoxAdapter(
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.center,
                        children: [
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                TmEyebrow(
                                  '${weekdayName(now)}, ${now.day} ${monthName(now)}',
                                ),
                                const SizedBox(height: TmSpace.x2),
                                Text(
                                  firstName == null || firstName.isEmpty
                                      ? greeting
                                      : '$greeting, $firstName',
                                  style: Theme.of(context)
                                      .textTheme
                                      .displaySmall,
                                ),
                              ],
                            ),
                          ),
                          const SizedBox(width: TmSpace.x3),
                          InkWell(
                            onTap: onOpenProfile,
                            customBorder: const CircleBorder(),
                            child: Padding(
                              padding: const EdgeInsets.all(4),
                              child: TmAvatar(
                                initials: state.user?.initials ?? 'T',
                                size: 46,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                  if (next != null)
                    SliverPadding(
                      padding: const EdgeInsets.fromLTRB(
                        TmSpace.page,
                        TmSpace.x5,
                        TmSpace.page,
                        0,
                      ),
                      sliver: SliverToBoxAdapter(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            const TmSectionLabel('Ближайшая поездка'),
                            TmAppear(
                              child: _NextTripCard(
                                trip: next,
                                onTap: () => _open(context, next),
                              ),
                            ),
                            _PrepCard(trip: next),
                          ],
                        ),
                      ),
                    ),
                  if (next == null || others.isNotEmpty || past.isNotEmpty)
                    SliverPadding(
                      padding: EdgeInsets.fromLTRB(
                        TmSpace.page,
                        next == null ? TmSpace.x6 : TmSpace.x8,
                        TmSpace.page,
                        0,
                      ),
                      sliver: SliverToBoxAdapter(
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.end,
                          children: [
                            Flexible(
                              child: Text(
                                trips.isEmpty
                                    ? 'Ваши поездки'
                                    : next == null
                                    ? 'Ваши поездки'
                                    : 'Другие поездки',
                                maxLines: 2,
                                overflow: TextOverflow.ellipsis,
                                style: Theme.of(context)
                                    .textTheme
                                    .headlineLarge,
                              ),
                            ),
                            const SizedBox(width: TmSpace.x2),
                            Padding(
                              padding: const EdgeInsets.only(bottom: 4),
                              child: Text(
                                trips.isEmpty
                                    ? ''
                                    : '${trips.length} ${russianPlural(trips.length, 'поездка', 'поездки', 'поездок')}',
                                style: Theme.of(context).textTheme.bodySmall,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  if (state.offline) ...[
                    SliverPadding(
                      padding: const EdgeInsets.fromLTRB(
                        TmSpace.page,
                        TmSpace.x4,
                        TmSpace.page,
                        0,
                      ),
                      sliver: SliverToBoxAdapter(
                        child: TmErrorBanner(
                          message: state.lastSynced == null
                              ? 'Нет сети. Сохранённые поездки появятся ниже после синхронизации.'
                              : 'Нет сети — показан сохранённый план от ${formatShortDate(state.lastSynced!)}.',
                          onRetry: state.refreshTrips,
                          retryLabel: 'Повторить',
                        ),
                      ),
                    ),
                  ] else if (state.tripsError != null && trips.isNotEmpty) ...[
                    SliverPadding(
                      padding: const EdgeInsets.fromLTRB(
                        TmSpace.page,
                        TmSpace.x4,
                        TmSpace.page,
                        0,
                      ),
                      sliver: SliverToBoxAdapter(
                        child: TmErrorBanner(
                          message: state.tripsError!,
                          onRetry: state.refreshTrips,
                        ),
                      ),
                    ),
                  ],
                  if (state.tripsLoading && trips.isEmpty)
                    SliverPadding(
                      padding: const EdgeInsets.fromLTRB(
                        TmSpace.page,
                        TmSpace.x5,
                        TmSpace.page,
                        0,
                      ),
                      sliver: SliverList.separated(
                        itemCount: 3,
                        separatorBuilder: (_, _) =>
                            const SizedBox(height: TmSpace.x3),
                        itemBuilder: (_, _) => const _TripCardSkeleton(),
                      ),
                    )
                  else if (trips.isEmpty)
                    SliverPadding(
                      padding: const EdgeInsets.fromLTRB(
                        TmSpace.page,
                        TmSpace.x5,
                        TmSpace.page,
                        TmSpace.x8,
                      ),
                      sliver: SliverToBoxAdapter(
                        child: TmEmptyState(
                          icon: Icons.explore_outlined,
                          title: 'Пока нет поездок',
                          message: 'Начните с выходных в Нижнем Новгороде. Выберите даты и интересы — TripMate соберёт дни по часам.',
                          actionLabel: 'Спланировать первую поездку',
                          onAction: onCreateTrip,
                        ),
                      ),
                    )
                  else ...[
                    SliverPadding(
                      padding: const EdgeInsets.fromLTRB(
                        TmSpace.page,
                        TmSpace.x5,
                        TmSpace.page,
                        0,
                      ),
                      sliver: SliverList.separated(
                        itemCount: others.length + (past.isEmpty ? 0 : 1),
                        separatorBuilder: (_, _) =>
                            const SizedBox(height: TmSpace.x3),
                        itemBuilder: (context, index) {
                          if (index < others.length) {
                            return TmAppear(
                              index: index,
                              child: TripCard(
                                trip: others[index],
                                onTap: () => _open(context, others[index]),
                              ),
                            );
                          }
                          return Padding(
                            padding: const EdgeInsets.only(
                              top: TmSpace.x5,
                              bottom: TmSpace.x2,
                            ),
                            child: const TmSectionLabel('Прошедшие поездки'),
                          );
                        },
                      ),
                    ),
                    if (past.isNotEmpty)
                      SliverPadding(
                        padding: const EdgeInsets.fromLTRB(
                          TmSpace.page,
                          TmSpace.x2,
                          TmSpace.page,
                          0,
                        ),
                        sliver: SliverList.separated(
                          itemCount: past.length,
                          separatorBuilder: (_, _) =>
                              const SizedBox(height: TmSpace.x3),
                          itemBuilder: (context, index) => TmAppear(
                            index: index,
                            child: TripCard(
                              trip: past[index],
                              muted: true,
                              onTap: () => _open(context, past[index]),
                            ),
                          ),
                        ),
                      ),
                  ],
                  const SliverToBoxAdapter(child: SizedBox(height: 120)),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  void _open(BuildContext context, Trip trip) {
    Navigator.of(context)
        .push<void>(tmPageRoute<void>(TripDetailScreen(trip: trip)));
  }
}

class TripCard extends StatelessWidget {
  const TripCard({
    super.key,
    required this.trip,
    required this.onTap,
    this.muted = false,
  });

  final Trip trip;
  final VoidCallback onTap;
  final bool muted;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final state = AppScope.of(context);
    final route = state.routeState(trip.id);
    final hasPlan = route.plans.isNotEmpty;
    final days = trip.daysUntilStart;

    final status = trip.isActive
        ? 'Идёт сейчас'
        : days != null
        ? daysUntilLabel(days)
        : 'Поездка прошла';

    return TmCard(
      padding: EdgeInsets.zero,
      shadow: !muted,
      onTap: onTap,
      semanticLabel: 'Открыть поездку ${trip.name}',
      child: Opacity(
        opacity: muted ? 0.62 : 1,
        child: Padding(
          padding: const EdgeInsets.all(TmSpace.x4),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Container(
                width: 62,
                padding: const EdgeInsets.symmetric(vertical: TmSpace.x3),
                decoration: BoxDecoration(
                  color: c.sunken,
                  borderRadius: BorderRadius.circular(TmRadius.sm),
                  border: Border.all(color: c.border),
                ),
                child: Column(
                  children: [
                    Text(
                      monthShort(trip.startDate).toUpperCase(),
                      style: Theme.of(context).textTheme.labelSmall
                          ?.copyWith(color: c.accentDeep, letterSpacing: 1.2),
                    ),
                    Text(
                      '${trip.startDate.day}',
                      style: TextStyle(
                        fontFamily: TmFonts.display,
                        fontSize: 30,
                        height: 1.1,
                        fontWeight: FontWeight.w600,
                        color: c.ink,
                      ),
                    ),
                    Text(
                      weekdayShort(trip.startDate),
                      style: Theme.of(context).textTheme.bodySmall
                          ?.copyWith(color: c.muted, fontSize: 11.5),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: TmSpace.x4),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            trip.name,
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: Theme.of(context).textTheme.headlineSmall,
                          ),
                        ),
                        const SizedBox(width: TmSpace.x2),
                        Icon(
                          Icons.arrow_forward_ios_rounded,
                          size: 14,
                          color: c.faint,
                        ),
                      ],
                    ),
                    const SizedBox(height: 3),
                    Text(
                      trip.subtitle,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                    const SizedBox(height: TmSpace.x3),
                    Wrap(
                      spacing: 6,
                      runSpacing: 6,
                      children: [
                        _MiniTag(
                          icon: hasPlan
                              ? Icons.check_circle_rounded
                              : Icons.auto_awesome_outlined,
                          label: hasPlan ? 'План готов' : 'Плана пока нет',
                          color: hasPlan ? c.success : c.muted,
                        ),
                        _MiniTag(
                          icon: Icons.payments_outlined,
                          label: trip.budget.formatted,
                          color: c.muted,
                        ),
                        if (!muted)
                          _MiniTag(
                            icon: Icons.event_outlined,
                            label: status,
                            color: trip.isActive ? c.accentDeep : c.muted,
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

/// The home screen's anticipation meter: how many days are left, in the same
/// serif numeral the rest of the app uses for dates.
class _CountdownBadge extends StatelessWidget {
  const _CountdownBadge({required this.trip});

  final Trip trip;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final theme = Theme.of(context);
    final days = trip.daysUntilStart;

    final String numeral;
    final String caption;
    if (trip.isActive) {
      final now = DateTime.now();
      final today = DateTime(now.year, now.month, now.day);
      final start = DateTime(
        trip.startDate.year,
        trip.startDate.month,
        trip.startDate.day,
      );
      final index = today.difference(start).inDays + 1;
      numeral = '$index';
      caption = '/ ${trip.dayCount}';
    } else if (days != null && days > 0) {
      numeral = '$days';
      caption = russianPlural(days, 'день', 'дня', 'дней');
    } else {
      numeral = '';
      caption = 'старт сегодня';
    }

    return MediaQuery.withClampedTextScaling(
      maxScaleFactor: 1.1,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.baseline,
        textBaseline: TextBaseline.alphabetic,
        children: [
          if (numeral.isNotEmpty) ...[
            Text(
              numeral,
              maxLines: 1,
              style: TextStyle(
                fontFamily: TmFonts.display,
                fontSize: 22,
                height: 1,
                fontWeight: FontWeight.w600,
                color: c.accentDeep,
                fontFeatures: const [FontFeature.tabularFigures()],
              ),
            ),
            const SizedBox(width: 3),
          ],
          Text(
            caption,
            maxLines: 1,
            softWrap: false,
            overflow: TextOverflow.ellipsis,
            style: theme.textTheme.bodySmall?.copyWith(
              color: c.muted,
              fontSize: 11,
            ),
          ),
        ],
      ),
    );
  }
}

/// One line of preparation under the postcard: the packing list, one tap away.
/// Shown only when the trip is close enough for it to matter.
class _PrepCard extends StatelessWidget {
  const _PrepCard({required this.trip});

  final Trip trip;

  @override
  Widget build(BuildContext context) {
    final state = AppScope.of(context);
    final items = state.packingFor(trip.id);
    final done = state.packingDoneFor(trip.id);
    final days = trip.daysUntilStart;
    final soon = trip.isActive || (days != null && days <= 14);
    if (!soon && done == 0) return const SizedBox.shrink();

    final c = context.colors;
    final theme = Theme.of(context);
    final total = items.length;
    final complete = total > 0 && done == total;

    return Padding(
      padding: const EdgeInsets.only(top: TmSpace.x3),
      child: Material(
        color: c.surface,
        borderRadius: BorderRadius.circular(TmRadius.sm),
        child: InkWell(
          onTap: () => showPackingSheet(context, trip),
          borderRadius: BorderRadius.circular(TmRadius.sm),
          child: Container(
            constraints: const BoxConstraints(minHeight: 52),
            padding: const EdgeInsets.fromLTRB(
              TmSpace.x3,
              TmSpace.x2,
              TmSpace.x2,
              TmSpace.x2,
            ),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(TmRadius.sm),
              border: Border.all(color: c.border),
            ),
            child: Row(
              children: [
                Icon(
                  complete ? Icons.task_alt_rounded : Icons.luggage_rounded,
                  size: 18,
                  color: complete ? c.success : c.accentDeep,
                ),
                const SizedBox(width: TmSpace.x2),
                Expanded(
                  child: Text(
                    complete
                        ? 'Сборы готовы — можно выезжать'
                        : 'Сборы: $done из $total',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.bodyMedium?.copyWith(
                      fontWeight: FontWeight.w500,
                    ),
                  ),
                ),
                const SizedBox(width: TmSpace.x2),
                SizedBox(
                  width: 54,
                  child: ClipRRect(
                    borderRadius: BorderRadius.circular(TmRadius.sm),
                    child: LinearProgressIndicator(
                      value: total == 0 ? 0 : done / total,
                      minHeight: 5,
                      backgroundColor: c.sunken,
                      valueColor: AlwaysStoppedAnimation(
                        complete ? c.success : c.accent,
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: TmSpace.x2),
                Icon(Icons.chevron_right_rounded, size: 18, color: c.faint),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _MiniTag extends StatelessWidget {
  const _MiniTag({
    required this.icon,
    required this.label,
    required this.color,
  });

  final IconData icon;
  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 13, color: color),
        const SizedBox(width: 4),
        Text(
          label,
          style: Theme.of(context).textTheme.bodySmall?.copyWith(
            color: color,
            fontSize: 12,
            fontWeight: FontWeight.w500,
          ),
        ),
      ],
    );
  }
}

class _TripCardSkeleton extends StatelessWidget {
  const _TripCardSkeleton();

  @override
  Widget build(BuildContext context) {
    return const TmCard(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          TmSkeleton(width: 62, height: 82, radius: TmRadius.sm),
          SizedBox(width: TmSpace.x4),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                TmSkeleton(width: 180, height: 20),
                SizedBox(height: 8),
                TmSkeleton(width: 130, height: 13),
                SizedBox(height: 14),
                TmSkeleton(width: 200, height: 13),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// The one screen-worthy element on the home view: the trip that is closest
/// in time, printed like a postcard — its own city on the horizon, the plan
/// one tap away.
class _NextTripCard extends StatelessWidget {
  const _NextTripCard({required this.trip, required this.onTap});

  final Trip trip;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final theme = Theme.of(context);
    final state = AppScope.of(context);
    final hasPlan = state.routeState(trip.id).plans.isNotEmpty;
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
      onTap: onTap,
      semanticLabel: 'Открыть поездку ${trip.name}',
      child: SizedBox(
        height: 238,
        child: Stack(
          fit: StackFit.expand,
          children: [
            Hero(
              tag: 'trip-art-${trip.id}',
              child: CityHorizon(city: trip.planningArea),
            ),
            // Paper fog: the copy sits on solid tone, the city rises below it.
            DecoratedBox(
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  begin: Alignment.topCenter,
                  end: Alignment.bottomCenter,
                  colors: [
                    c.surface,
                    c.surface,
                    c.surface.withValues(alpha: 0.86),
                    c.surface.withValues(alpha: 0),
                  ],
                  stops: const [0, 0.44, 0.62, 0.88],
                ),
              ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(
                TmSpace.x5,
                TmSpace.x5,
                TmSpace.x5,
                TmSpace.x5,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 11,
                          vertical: 5,
                        ),
                        decoration: BoxDecoration(
                          color: c.accentSoft,
                          borderRadius: BorderRadius.circular(TmRadius.pill),
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Container(
                              width: 6,
                              height: 6,
                              decoration: BoxDecoration(
                                color: c.accent,
                                shape: BoxShape.circle,
                              ),
                            ),
                            const SizedBox(width: 6),
                            Text(
                              status,
                              style: theme.textTheme.labelSmall?.copyWith(
                                color: c.accentDeep,
                                fontWeight: FontWeight.w600,
                                letterSpacing: 0.2,
                              ),
                            ),
                          ],
                        ),
                      ),
                      const Spacer(),
                      _CountdownBadge(trip: trip),
                    ],
                  ),
                  const SizedBox(height: TmSpace.x3),
                  Text(
                    trip.name,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.displaySmall?.copyWith(height: 1.12),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    trip.subtitle,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.bodySmall,
                  ),
                  const Spacer(),
                  Row(
                    children: [
                      if (hasPlan)
                        Flexible(
                          child: Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Icon(
                                Icons.check_circle_rounded,
                                size: 16,
                                color: c.accent,
                              ),
                              const SizedBox(width: 5),
                              Flexible(
                                child: Text(
                                  'План готов',
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: theme.textTheme.bodySmall?.copyWith(
                                    color: c.accentDeep,
                                    fontWeight: FontWeight.w500,
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ),
                      const Spacer(),
                      Flexible(
                        child: Container(
                          padding: const EdgeInsets.fromLTRB(14, 9, 11, 9),
                          decoration: BoxDecoration(
                            color: c.accent,
                            borderRadius: BorderRadius.circular(TmRadius.pill),
                            boxShadow: TmShadows.soft(c),
                          ),
                          child: Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Flexible(
                                child: Text(
                                  hasPlan ? 'Открыть план' : 'Собрать план',
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: theme.textTheme.labelLarge?.copyWith(
                                    color: c.onAccent,
                                    fontWeight: FontWeight.w600,
                                  ),
                                ),
                              ),
                              const SizedBox(width: 4),
                              Icon(
                                Icons.arrow_forward_rounded,
                                size: 17,
                                color: c.onAccent,
                              ),
                            ],
                          ),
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
    );
  }
}
