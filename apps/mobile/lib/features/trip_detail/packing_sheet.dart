import 'package:material_ui/material_ui.dart';

import '../../app_scope.dart';
import '../../core/models/models.dart';
import '../../core/session/packing.dart';
import '../../core/theme/tokens.dart';
import '../../widgets/ui.dart';

/// The one card on a trip that is about the traveller rather than the city:
/// what still has to go into the bag. It is the reason to come back to the
/// app on the evening before the train.
class PackingCard extends StatelessWidget {
  const PackingCard({super.key, required this.trip});

  final Trip trip;

  @override
  Widget build(BuildContext context) {
    final state = AppScope.of(context);
    final items = state.packingFor(trip.id);
    final done = state.packingDoneFor(trip.id);
    final total = items.length;
    final c = context.colors;
    final theme = Theme.of(context);
    final complete = total > 0 && done == total;

    return TmCard(
      onTap: () => showPackingSheet(context, trip),
      semanticLabel: 'Сборы: отмечено $done из $total. Открыть список',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(
                complete ? Icons.task_alt_rounded : Icons.luggage_rounded,
                size: 18,
                color: c.accentDeep,
              ),
              const SizedBox(width: TmSpace.x2),
              Expanded(child: TmEyebrow('Сборы')),
              Text(
                '$done / $total',
                style: theme.textTheme.labelLarge?.copyWith(
                  color: complete ? c.success : c.muted,
                  fontFeatures: const [FontFeature.tabularFigures()],
                ),
              ),
            ],
          ),
          const SizedBox(height: TmSpace.x3),
          ClipRRect(
            borderRadius: BorderRadius.circular(TmRadius.sm),
            child: LinearProgressIndicator(
              value: total == 0 ? 0 : done / total,
              minHeight: 6,
              backgroundColor: c.sunken,
              valueColor: AlwaysStoppedAnimation(
                complete ? c.success : c.accent,
              ),
            ),
          ),
          const SizedBox(height: TmSpace.x3),
          Text(
            complete
                ? 'Всё собрано. Хорошей дороги!'
                : 'Список вещей хранится на устройстве и работает без сети.',
            style: theme.textTheme.bodySmall,
          ),
        ],
      ),
    );
  }
}

Future<void> showPackingSheet(BuildContext context, Trip trip) {
  return showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    backgroundColor: Colors.transparent,
    builder: (_) => PackingSheet(trip: trip),
  );
}

class PackingSheet extends StatefulWidget {
  const PackingSheet({super.key, required this.trip});

  final Trip trip;

  @override
  State<PackingSheet> createState() => _PackingSheetState();
}

class _PackingSheetState extends State<PackingSheet> {
  final _controller = TextEditingController();
  final _focus = FocusNode();
  String? _error;

  @override
  void dispose() {
    _controller.dispose();
    _focus.dispose();
    super.dispose();
  }

  Future<void> _add() async {
    final text = _controller.text.trim();
    if (text.isEmpty) {
      setState(() => _error = 'Напишите, что взять');
      _focus.requestFocus();
      return;
    }
    if (text.length > 60) {
      setState(() => _error = 'Слишком длинно — до 60 символов');
      return;
    }
    final before = AppScope.read(context).packingFor(widget.trip.id).length;
    await AppScope.read(context).addPackingItem(widget.trip.id, text);
    if (!mounted) return;
    final after = AppScope.read(context).packingFor(widget.trip.id).length;
    setState(() => _error = after == before ? 'Такое уже есть в списке' : null);
    if (_error == null) {
      _controller.clear();
      _focus.requestFocus();
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final theme = Theme.of(context);
    final state = AppScope.of(context);
    final items = state.packingFor(widget.trip.id);
    final done = state.packingDoneFor(widget.trip.id);

    return DraggableScrollableSheet(
      expand: false,
      initialChildSize: 0.72,
      minChildSize: 0.42,
      maxChildSize: 0.94,
      builder: (context, scrollController) => Material(
        type: MaterialType.transparency,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: c.bg,
            borderRadius: const BorderRadius.vertical(
              top: Radius.circular(TmRadius.md),
            ),
            border: Border.all(color: c.border),
          ),
          child: Column(
            children: [
              const SizedBox(height: TmSpace.x3),
              Container(
                width: 40,
                height: 4,
                decoration: BoxDecoration(
                  color: c.borderStrong,
                  borderRadius: BorderRadius.circular(2),
                ),
              ),
              Padding(
                padding: const EdgeInsets.fromLTRB(
                  TmSpace.page,
                  TmSpace.x4,
                  TmSpace.x3,
                  TmSpace.x2,
                ),
                child: Row(
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          TmEyebrow('Сборы'),
                          const SizedBox(height: TmSpace.x1),
                          Text(
                            '$done из ${items.length} готово',
                            style: theme.textTheme.headlineSmall,
                          ),
                        ],
                      ),
                    ),
                    IconButton(
                      tooltip: 'Закрыть',
                      onPressed: () => Navigator.of(context).maybePop(),
                      icon: const Icon(Icons.close_rounded, size: 22),
                    ),
                  ],
                ),
              ),
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: TmSpace.page),
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(TmRadius.sm),
                  child: LinearProgressIndicator(
                    value: items.isEmpty ? 0 : done / items.length,
                    minHeight: 6,
                    backgroundColor: c.sunken,
                    valueColor: AlwaysStoppedAnimation(
                      items.isNotEmpty && done == items.length
                          ? c.success
                          : c.accent,
                    ),
                  ),
                ),
              ),
              const SizedBox(height: TmSpace.x3),
              Expanded(
                child: ListView.builder(
                  controller: scrollController,
                  padding: const EdgeInsets.fromLTRB(
                    TmSpace.x2,
                    TmSpace.x2,
                    TmSpace.x2,
                    TmSpace.x8,
                  ),
                  itemCount: items.length + 1,
                  itemBuilder: (context, index) {
                    if (index == items.length) {
                      return Padding(
                        padding: const EdgeInsets.fromLTRB(
                          TmSpace.x3,
                          TmSpace.x3,
                          TmSpace.x3,
                          0,
                        ),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            _AddField(
                              controller: _controller,
                              focus: _focus,
                              error: _error,
                              onSubmitted: _add,
                            ),
                            const SizedBox(height: TmSpace.x3),
                            TextButton.icon(
                              onPressed: () =>
                                  state.resetPacking(widget.trip.id),
                              icon: const Icon(
                                Icons.restart_alt_rounded,
                                size: 18,
                              ),
                              label: const Text('Сбросить список'),
                            ),
                          ],
                        ),
                      );
                    }
                    final item = items[index];
                    return _PackingRow(
                      item: item,
                      onToggle: () =>
                          state.togglePackingItem(widget.trip.id, item.key),
                      onRemove: () =>
                          state.removePackingItem(widget.trip.id, item.key),
                    );
                  },
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _PackingRow extends StatelessWidget {
  const _PackingRow({
    required this.item,
    required this.onToggle,
    required this.onRemove,
  });

  final PackingItem item;
  final VoidCallback onToggle;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      checked: item.done,
      label: item.label,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: TmSpace.x3),
        child: Row(
          children: [
            Expanded(
              child: InkWell(
                onTap: onToggle,
                borderRadius: BorderRadius.circular(TmRadius.sm),
                child: ConstrainedBox(
                  constraints: const BoxConstraints(minHeight: 48),
                  child: Row(
                    children: [
                      AnimatedContainer(
                        duration: const Duration(milliseconds: 140),
                        width: 24,
                        height: 24,
                        decoration: BoxDecoration(
                          color: item.done ? c.accent : Colors.transparent,
                          borderRadius: BorderRadius.circular(8),
                          border: Border.all(
                            color: item.done ? c.accent : c.borderStrong,
                            width: 1.5,
                          ),
                        ),
                        child: item.done
                            ? Icon(
                                Icons.check_rounded,
                                size: 16,
                                color: c.onAccent,
                              )
                            : null,
                      ),
                      const SizedBox(width: TmSpace.x3),
                      Expanded(
                        child: Padding(
                          padding: const EdgeInsets.symmetric(
                            vertical: TmSpace.x2,
                          ),
                          child: Text(
                            item.label,
                            style: Theme.of(context).textTheme.bodyMedium
                                ?.copyWith(
                                  color: item.done ? c.faint : c.ink,
                                  decoration: item.done
                                      ? TextDecoration.lineThrough
                                      : null,
                                  decorationColor: c.faint,
                                ),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
            IconButton(
              tooltip: 'Убрать из списка',
              onPressed: onRemove,
              icon: Icon(Icons.close_rounded, size: 18, color: c.faint),
            ),
          ],
        ),
      ),
    );
  }
}

class _AddField extends StatelessWidget {
  const _AddField({
    required this.controller,
    required this.focus,
    required this.error,
    required this.onSubmitted,
  });

  final TextEditingController controller;
  final FocusNode focus;
  final String? error;
  final VoidCallback onSubmitted;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        TextField(
          controller: controller,
          focusNode: focus,
          textInputAction: TextInputAction.done,
          onSubmitted: (_) => onSubmitted(),
          decoration: InputDecoration(
            hintText: 'Добавить вещь',
            errorText: error,
            isDense: true,
            suffixIcon: IconButton(
              tooltip: 'Добавить в список',
              onPressed: onSubmitted,
              icon: const Icon(Icons.add_rounded),
            ),
          ),
        ),
        const SizedBox(height: TmSpace.x1),
        Text(
          'Например: термос, сменные носки',
          style: Theme.of(context).textTheme.bodySmall
              ?.copyWith(color: c.faint),
        ),
      ],
    );
  }
}
