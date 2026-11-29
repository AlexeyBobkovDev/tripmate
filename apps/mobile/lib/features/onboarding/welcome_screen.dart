import 'package:material_ui/material_ui.dart';

import '../../app_scope.dart';
import '../../core/format.dart';
import '../../core/theme/tokens.dart';
import '../../widgets/city_illustration.dart';
import '../../widgets/ui.dart';
import '../profile/server_dialog.dart';
import 'create_profile_screen.dart';

class WelcomeScreen extends StatelessWidget {
  const WelcomeScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final reduce = prefersReducedMotion(context);

    return Scaffold(
      body: SafeArea(
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 560),
            child: LayoutBuilder(
              builder: (context, constraints) {
                final compact = constraints.maxHeight < 720;
                final tight = constraints.maxHeight < 600;

                return Padding(
                  padding: EdgeInsets.fromLTRB(
                    TmSpace.page,
                    compact ? TmSpace.x3 : TmSpace.x5,
                    TmSpace.page,
                    compact ? TmSpace.x3 : TmSpace.x6,
                  ),
                  child: TweenAnimationBuilder<double>(
                    tween: Tween(begin: 0, end: 1),
                    duration: reduce
                        ? Duration.zero
                        : const Duration(milliseconds: 420),
                    curve: Curves.easeOutCubic,
                    builder: (context, value, child) => Opacity(
                      opacity: value,
                      child: Transform.translate(
                        offset: Offset(0, 12 * (1 - value)),
                        child: child,
                      ),
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const _TopBar(),
                        SizedBox(height: compact ? TmSpace.x3 : TmSpace.x4),
                        Expanded(
                          child: _IllustrationFrame(
                            eyebrow:
                                '${formatDayMonth(DateTime.now())} · Нижний Новгород',
                          ),
                        ),
                        SizedBox(height: compact ? TmSpace.x4 : TmSpace.x6),
                        const TmEyebrow('TripMate · планировщик поездок'),
                        const SizedBox(height: TmSpace.x2),
                        Text(
                          'Три дня.\nОдин план,\nкоторый сбудется.',
                          style: Theme.of(context).textTheme.displayLarge
                              ?.copyWith(
                                fontSize: tight
                                    ? 30
                                    : (compact ? 34 : 40),
                                height: 1.06,
                              ),
                        ),
                        SizedBox(height: compact ? TmSpace.x2 : TmSpace.x3),
                        Text(
                          'Дни по часам, пешие переходы и часы работы — '
                          'и любой пункт меняется в два касания.',
                          style: Theme.of(context).textTheme.bodyMedium
                              ?.copyWith(
                                color: context.colors.muted,
                                height: 1.45,
                              ),
                        ),
                        if (!tight) ...[
                          SizedBox(height: compact ? TmSpace.x3 : TmSpace.x4),
                          const _FeatureStrip(),
                        ],
                        SizedBox(height: compact ? TmSpace.x3 : TmSpace.x5),
                        SizedBox(
                          width: double.infinity,
                          child: FilledButton(
                            onPressed: () => Navigator.of(context).push(
                              MaterialPageRoute<void>(
                                builder: (_) => const CreateProfileScreen(),
                              ),
                            ),
                            child: const Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                Flexible(
                                  child: Text(
                                    'Спланировать поездку',
                                    maxLines: 1,
                                    overflow: TextOverflow.ellipsis,
                                  ),
                                ),
                                SizedBox(width: TmSpace.x2),
                                Icon(Icons.arrow_forward_rounded, size: 18),
                              ],
                            ),
                          ),
                        ),
                        SizedBox(height: compact ? 0 : TmSpace.x1),
                        Center(
                          child: TextButton(
                            onPressed: () => _showConnectDialog(context),
                            child: const Text('У меня уже есть профиль'),
                          ),
                        ),
                      ],
                    ),
                  ),
                );
              },
            ),
          ),
        ),
      ),
    );
  }
}

class _FeatureStrip extends StatelessWidget {
  const _FeatureStrip();

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: TmSpace.x3,
        vertical: TmSpace.x3,
      ),
      decoration: BoxDecoration(
        color: c.surface,
        borderRadius: BorderRadius.circular(TmRadius.md),
        border: Border.all(color: c.border),
      ),
      child: const Row(
        children: [
          Expanded(
            child: _Feature(icon: Icons.schedule_rounded, text: 'По часам'),
          ),
          SizedBox(width: TmSpace.x2),
          Expanded(
            child: _Feature(icon: Icons.directions_walk_rounded, text: 'Пешком'),
          ),
          SizedBox(width: TmSpace.x2),
          Expanded(
            child: _Feature(icon: Icons.group_outlined, text: 'Вместе'),
          ),
        ],
      ),
    );
  }
}

class _Feature extends StatelessWidget {
  const _Feature({required this.icon, required this.text});

  final IconData icon;
  final String text;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 16, color: c.accentDeep),
        const SizedBox(width: 6),
        Flexible(
          child: Text(
            text,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.labelLarge,
          ),
        ),
      ],
    );
  }
}

Future<void> _showConnectDialog(BuildContext context) async {
  final state = AppScope.of(context);
  final messenger = ScaffoldMessenger.of(context);

  final id = await showDialog<int>(
    context: context,
    builder: (_) => const _ConnectDialog(),
  );

  if (id == null) return;
  // Let the dialog finish its exit animation before the home view changes,
  // otherwise the rebuilt screen can land mid-transition.
  await Future<void>.delayed(const Duration(milliseconds: 320));
  try {
    await state.connectExistingProfile(id);
  } catch (e) {
    if (!messenger.mounted) return;
    messenger.showSnackBar(
      SnackBar(content: Text('Не удалось открыть профиль: $e')),
    );
  }
}

class _ConnectDialog extends StatefulWidget {
  const _ConnectDialog();

  @override
  State<_ConnectDialog> createState() => _ConnectDialogState();
}

class _ConnectDialogState extends State<_ConnectDialog> {
  final _controller = TextEditingController();
  String? _error;

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _submit() {
    final parsed = int.tryParse(_controller.text.trim());
    if (parsed == null || parsed <= 0) {
      setState(() => _error = 'Введите номер профиля с сервера.');
      return;
    }
    Navigator.of(context).pop(parsed);
  }

  @override
  Widget build(BuildContext context) {
    final state = AppScope.of(context);
    return AlertDialog(
      title: const Text('Подключиться к профилю'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'Введите номер профиля, который уже есть на сервере. '
            'Пока вход по паролю не открыт.',
          ),
          const SizedBox(height: TmSpace.x3),
          TextField(
            controller: _controller,
            keyboardType: TextInputType.number,
            autofocus: true,
            decoration: InputDecoration(
              labelText: 'Номер профиля',
              hintText: '1',
              errorText: _error,
            ),
            onSubmitted: (_) => _submit(),
          ),
          const SizedBox(height: TmSpace.x2),
          TextButton(
            onPressed: () => showServerAddressDialog(context),
            style: TextButton.styleFrom(padding: EdgeInsets.zero),
            child: const Text('Изменить адрес сервера'),
          ),
          if (state.baseUrl.isNotEmpty)
            Text(
              'Сейчас: ${state.baseUrl}',
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: Theme.of(context).textTheme.bodySmall,
            ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Отмена'),
        ),
        FilledButton(onPressed: _submit, child: const Text('Открыть профиль')),
      ],
    );
  }
}

class _TopBar extends StatelessWidget {
  const _TopBar();

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Row(
      children: [
        Container(
          width: 38,
          height: 38,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: c.accent,
            borderRadius: BorderRadius.circular(TmRadius.sm),
          ),
          child: Text(
            'T',
            style: TextStyle(
              fontFamily: TmFonts.display,
              fontSize: 22,
              height: 1.1,
              fontWeight: FontWeight.w600,
              color: c.onAccent,
            ),
          ),
        ),
        const SizedBox(width: TmSpace.x3),
        Expanded(
          child: Text(
            'TripMate',
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.titleLarge,
          ),
        ),
        const SizedBox(width: TmSpace.x2),
        Flexible(
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
            decoration: BoxDecoration(
              color: c.surface,
              borderRadius: BorderRadius.circular(TmRadius.pill),
              border: Border.all(color: c.border),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(Icons.place_outlined, size: 13, color: c.accentDeep),
                const SizedBox(width: 4),
                Flexible(
                  child: Text(
                    'Нижний Новгород',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.labelMedium
                        ?.copyWith(color: c.ink),
                  ),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}

class _IllustrationFrame extends StatelessWidget {
  const _IllustrationFrame({required this.eyebrow});

  final String eyebrow;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      constraints: const BoxConstraints(minHeight: 96),
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(22),
        border: Border.all(color: c.border),
        boxShadow: TmShadows.soft(c),
      ),
      clipBehavior: Clip.antiAlias,
      child: LayoutBuilder(
        builder: (context, constraints) => Stack(
          fit: StackFit.expand,
          children: [
            CityIllustration(height: constraints.maxHeight),
            Positioned(
              left: TmSpace.x4,
              bottom: TmSpace.x3,
              child: Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 10,
                  vertical: 6,
                ),
                decoration: BoxDecoration(
                  color: c.surface.withValues(alpha: 0.92),
                  borderRadius: BorderRadius.circular(TmRadius.pill),
                  border: Border.all(color: c.border),
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(
                      Icons.wb_twilight_rounded,
                      size: 14,
                      color: c.accentDeep,
                    ),
                    const SizedBox(width: 6),
                    Flexible(child: TmEyebrow(eyebrow, color: c.ink)),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
