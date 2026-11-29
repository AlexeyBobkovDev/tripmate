import 'package:material_ui/material_ui.dart';

import '../../app_scope.dart';
import '../../core/format.dart';
import '../../core/theme/tokens.dart';
import '../../widgets/ui.dart';
import 'server_dialog.dart';

class ProfileScreen extends StatelessWidget {
  const ProfileScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final state = AppScope.of(context);
    final c = context.colors;
    final user = state.user;
    final trips = state.trips;
    final upcoming = trips.where((t) => !t.isPast).length;

    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 680),
            child: ListView(
              padding: const EdgeInsets.fromLTRB(
                TmSpace.page,
                TmSpace.x4,
                TmSpace.page,
                TmSpace.x12,
              ),
              children: [
                const TmEyebrow('Ваш профиль'),
                const SizedBox(height: TmSpace.x4),
                Row(
                  children: [
                    TmAvatar(initials: user?.initials ?? 'T', size: 72),
                    const SizedBox(width: TmSpace.x4),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            user?.fullName.isNotEmpty == true
                                ? user!.fullName
                                : 'Путешественник',
                            style: Theme.of(context).textTheme.headlineMedium,
                          ),
                          if (user != null && user.username.isNotEmpty)
                            Text(
                              '@${user.username}',
                              style: Theme.of(context).textTheme.bodyMedium
                                  ?.copyWith(color: c.muted),
                            ),
                          const SizedBox(height: TmSpace.x1),
                          Text(
                            'Участник #${user?.id ?? '—'}',
                            style: Theme.of(context).textTheme.bodySmall
                                ?.copyWith(color: c.faint),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
                if ((user?.description ?? '').trim().isNotEmpty) ...[
                  const SizedBox(height: TmSpace.x4),
                  Text(
                    user!.description,
                    style: Theme.of(context).textTheme.bodyMedium,
                  ),
                ],
                const SizedBox(height: TmSpace.x6),
                Row(
                  children: [
                    Expanded(
                      child: _CountCard(
                        value: '${trips.length}',
                        label: 'поездок',
                      ),
                    ),
                    const SizedBox(width: TmSpace.x3),
                    Expanded(
                      child: _CountCard(value: '$upcoming', label: 'впереди'),
                    ),
                  ],
                ),
                const SizedBox(height: TmSpace.x5),
                TmCard(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      const TmSectionLabel('Аккаунт'),
                      _InfoRow(
                        icon: Icons.alternate_email_rounded,
                        label: 'Почта',
                        value: user?.email.isNotEmpty == true
                            ? user!.email
                            : '—',
                      ),
                      const SizedBox(height: TmSpace.x3),
                      _InfoRow(
                        icon: Icons.phone_outlined,
                        label: 'Телефон',
                        value: user?.phoneNumber.isNotEmpty == true
                            ? user!.phoneNumber
                            : '—',
                      ),
                      const SizedBox(height: TmSpace.x3),
                      _InfoRow(
                        icon: Icons.cake_outlined,
                        label: 'Дата рождения',
                        value: user?.birthDate.isNotEmpty == true
                            ? user!.birthDate
                            : '—',
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: TmSpace.x4),
                TmCard(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      TmSectionLabel(
                        'Сервер',
                        trailing: TextButton(
                          onPressed: () => showServerAddressDialog(context),
                          child: const Text('Изменить'),
                        ),
                      ),
                      Text(
                        state.baseUrl,
                        style: Theme.of(context).textTheme.titleSmall
                            ?.copyWith(color: c.ink),
                      ),
                      const SizedBox(height: TmSpace.x2),
                      Row(
                        children: [
                          Icon(
                            state.offline
                                ? Icons.cloud_off_rounded
                                : Icons.cloud_done_rounded,
                            size: 15,
                            color: state.offline ? c.accentDeep : c.success,
                          ),
                          const SizedBox(width: 5),
                          Expanded(
                            child: Text(
                              state.offline
                                  ? 'Нет сети — показаны сохранённые поездки'
                                  : state.lastSynced == null
                                  ? 'Ещё не синхронизировано'
                                  : 'Синхронизировано ${formatClock(state.lastSynced)} · ${formatShortDate(state.lastSynced!)}',
                              style: Theme.of(context).textTheme.bodySmall,
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: TmSpace.x4),
                      SizedBox(
                        width: double.infinity,
                        child: OutlinedButton.icon(
                          onPressed: state.tripsLoading
                              ? null
                              : state.refreshTrips,
                          icon: state.tripsLoading
                              ? const SizedBox(
                                  width: 16,
                                  height: 16,
                                  child: CircularProgressIndicator(
                                    strokeWidth: 2,
                                  ),
                                )
                              : const Icon(Icons.sync_rounded, size: 18),
                          label: Text(
                            state.tripsLoading ? 'Синхронизация…' : 'Обновить',
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: TmSpace.x4),
                TmCard(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      const TmSectionLabel('О приложении'),
                      Text(
                        'TripMate собирает дни по часам для Нижнего Новгорода: пешие переходы, часы работы и замену любого пункта в два касания. Москва и Санкт-Петербург появятся в каталоге планировщика.',
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                      const SizedBox(height: TmSpace.x3),
                      Text(
                        'Версия 1.0.0 · пилотный выпуск',
                        style: Theme.of(context).textTheme.bodySmall
                            ?.copyWith(color: c.faint),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: TmSpace.x5),
                TextButton.icon(
                  onPressed: () => _confirmSignOut(context),
                  style: TextButton.styleFrom(
                    foregroundColor: Theme.of(context).colorScheme.error,
                  ),
                  icon: const Icon(Icons.logout_rounded, size: 17),
                  label: const Text('Выйти на этом телефоне'),
                ),
                const SizedBox(height: TmSpace.x2),
                Text(
                  'Выход удалит сохранённый профиль и поездки с этого телефона. Аккаунт останется на сервере.',
                  style: Theme.of(context).textTheme.bodySmall
                      ?.copyWith(color: c.faint),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Future<void> _confirmSignOut(BuildContext context) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('Выйти?'),
        content: const Text(
          'Поездки останутся на сервере. Телефон забудет профиль, пока вы не подключите его снова.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Остаться'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Выйти'),
          ),
        ],
      ),
    );
    if (confirmed == true && context.mounted) {
      await AppScope.read(context).signOut();
    }
  }
}

class _CountCard extends StatelessWidget {
  const _CountCard({required this.value, required this.label});

  final String value;
  final String label;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return TmCard(
      padding: const EdgeInsets.symmetric(
        vertical: TmSpace.x4,
        horizontal: TmSpace.x4,
      ),
      child: Row(
        children: [
          Text(
            value,
            style: TextStyle(
              fontFamily: TmFonts.display,
              fontSize: 30,
              height: 1.1,
              fontWeight: FontWeight.w600,
              color: c.accentDeep,
            ),
          ),
          const SizedBox(width: TmSpace.x2),
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Text(label, style: Theme.of(context).textTheme.bodySmall),
          ),
        ],
      ),
    );
  }
}

class _InfoRow extends StatelessWidget {
  const _InfoRow({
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
        Icon(icon, size: 17, color: c.muted),
        const SizedBox(width: TmSpace.x3),
        Text(label, style: Theme.of(context).textTheme.bodySmall),
        const Spacer(),
        Flexible(
          child: Text(
            value,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            textAlign: TextAlign.right,
            style: Theme.of(context).textTheme.titleSmall,
          ),
        ),
      ],
    );
  }
}
