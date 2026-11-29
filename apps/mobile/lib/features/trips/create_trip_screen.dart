import 'package:material_ui/material_ui.dart';

import '../../app_scope.dart';
import '../../core/api/api_client.dart';
import '../../core/format.dart';
import '../../core/models/models.dart';
import '../../core/theme/tokens.dart';
import '../../widgets/ui.dart';

class CreateTripScreen extends StatefulWidget {
  const CreateTripScreen({super.key});

  @override
  State<CreateTripScreen> createState() => _CreateTripScreenState();
}

class _CreateTripScreenState extends State<CreateTripScreen> {
  final _formKey = GlobalKey<FormState>();
  final _name = TextEditingController();
  final _budget = TextEditingController(text: '15000');
  final _mealBudgets = <String, TextEditingController>{
    'breakfast': TextEditingController(text: '500'),
    'lunch': TextEditingController(text: '1200'),
    'dinner': TextEditingController(text: '2000'),
  };

  int _cityIndex = 0;
  DateTimeRange? _range;
  TimeOfDay _dayStart = const TimeOfDay(hour: 9, minute: 0);
  TimeOfDay _dayEnd = const TimeOfDay(hour: 21, minute: 0);
  final Set<String> _mealTypes = {'breakfast', 'lunch', 'dinner'};
  final Set<String> _interests = {'history', 'architecture'};
  bool _submitting = false;
  String? _error;
  bool _nameTouched = false;

  City get _city => tripCities[_cityIndex];

  @override
  void initState() {
    super.initState();
    _range = _defaultRange();
    _name.text = _suggestedName();
  }

  @override
  void dispose() {
    _name.dispose();
    _budget.dispose();
    for (final controller in _mealBudgets.values) {
      controller.dispose();
    }
    super.dispose();
  }

  DateTimeRange _defaultRange() {
    final now = DateTime.now();
    final today = dateOnly(now);
    final daysToSaturday = (DateTime.saturday - today.weekday + 7) % 7;
    final start = today.add(
      Duration(days: daysToSaturday == 0 ? 7 : daysToSaturday),
    );
    return DateTimeRange(start: start, end: start.add(const Duration(days: 2)));
  }

  String _suggestedName() {
    final month = monthName(_range?.start ?? DateTime.now());
    return '${_city.displayName} в $month';
  }

  Future<void> _pickRange() async {
    final now = dateOnly(DateTime.now());
    final picked = await showDateRangePicker(
      context: context,
      firstDate: now,
      lastDate: now.add(const Duration(days: 730)),
      initialDateRange: _range,
      helpText: 'Даты поездки',
      saveText: 'Выбрать',
      builder: (context, child) => Theme(
        data: Theme.of(context).copyWith(
          datePickerTheme: Theme.of(context).datePickerTheme.copyWith(
            rangePickerBackgroundColor: context.colors.bg,
            rangePickerSurfaceTintColor: Colors.transparent,
          ),
        ),
        child: child!,
      ),
    );
    if (picked == null) return;
    final nights = picked.end.difference(picked.start).inDays + 1;
    if (nights > 30) {
      setState(() => _error = 'Поездка может длиться не больше 30 дней.');
      return;
    }
    setState(() {
      _range = picked;
      _error = null;
      if (!_nameTouched) _name.text = _suggestedName();
    });
  }

  Future<void> _pickTime({required bool start}) async {
    final picked = await showTimePicker(
      context: context,
      initialTime: start ? _dayStart : _dayEnd,
      helpText: start ? 'День начинается' : 'День заканчивается',
    );
    if (picked == null) return;
    setState(() {
      if (start) {
        _dayStart = picked;
      } else {
        _dayEnd = picked;
      }
    });
  }

  int get _dayMinutes {
    final start = _dayStart.hour * 60 + _dayStart.minute;
    final end = _dayEnd.hour * 60 + _dayEnd.minute;
    return end - start;
  }

  String? _validate() {
    if (!_formKey.currentState!.validate()) return null;
    if (_range == null) return 'Выберите даты поездки.';
    if (_dayMinutes < 240) return 'Оставьте на день хотя бы четыре часа.';
    if (_interests.isEmpty)
      return 'Выберите хотя бы один интерес — так у плана будет направление.';
    if (_mealTypes.isEmpty) {
      return 'Оставьте хотя бы один приём пищи, иначе в дне не будет еды.';
    }
    return null;
  }

  Future<void> _submit() async {
    FocusScope.of(context).unfocus();
    final problem = _validate();
    if (problem != null) {
      setState(() => _error = problem);
      return;
    }
    setState(() {
      _error = null;
      _submitting = true;
    });

    final meals = defaultMeals()
        .where((meal) => _mealTypes.contains(meal.type))
        .map(
          (meal) => MealRequirement(
            type: meal.type,
            start: meal.start,
            end: meal.end,
            durationMinutes: meal.durationMinutes,
            budget: Money(
              amountMinorUnits:
                  (int.tryParse(_mealBudgets[meal.type]!.text.trim()) ?? 0) *
                  100,
            ),
          ),
        )
        .toList(growable: false);

    try {
      final trip = await AppScope.read(context).createTrip(
        TripDraft(
          name: _name.text.trim(),
          city: _city,
          startDate: _range!.start,
          endDate: _range!.end,
          scheduleStart: formatTimeOfDay(_dayStart),
          scheduleEnd: formatTimeOfDay(_dayEnd),
          meals: meals,
          budgetMinorUnits:
              (int.tryParse(_budget.text.replaceAll(' ', '')) ?? 0) * 100,
          interests: _interests.toList(growable: false),
        ),
      );
      if (!mounted) return;
      Navigator.of(context).pop(trip);
    } on ApiException catch (e) {
      setState(() {
        _submitting = false;
        _error = e.message;
      });
    } catch (e) {
      setState(() {
        _submitting = false;
        _error = 'Не удалось сохранить поездку. $e';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final reduce = prefersReducedMotion(context);
    final days = _range == null
        ? 0
        : _range!.end.difference(_range!.start).inDays + 1;

    return Scaffold(
      appBar: AppBar(
        leading: IconButton(
          tooltip: 'Назад',
          icon: const Icon(Icons.close_rounded),
          onPressed: () => Navigator.of(context).maybePop(),
        ),
        title: const TmEyebrow('Новая поездка'),
      ),
      body: SafeArea(
        bottom: false,
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 640),
            child: Form(
              key: _formKey,
              child: ListView(
                padding: const EdgeInsets.fromLTRB(
                  TmSpace.page,
                  TmSpace.x2,
                  TmSpace.page,
                  TmSpace.x6,
                ),
                children: [
                  Text(
                    'Куда едем?',
                    style: Theme.of(context).textTheme.displayMedium,
                  ),
                  const SizedBox(height: TmSpace.x2),
                  Text(
                    'Задайте форму поездки — TripMate заполнит часы вокруг ваших приёмов пищи и бюджета.',
                    style: Theme.of(context).textTheme.bodyMedium
                        ?.copyWith(color: c.muted),
                  ),
                  const SizedBox(height: TmSpace.x5),
                  AnimatedSize(
                    duration: reduce ? Duration.zero : TmDuration.base,
                    curve: Curves.easeOutCubic,
                    child: _error == null
                        ? const SizedBox(width: double.infinity)
                        : Padding(
                            padding: const EdgeInsets.only(bottom: TmSpace.x4),
                            child: TmErrorBanner(message: _error!),
                          ),
                  ),
                  TmCard(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const TmSectionLabel('Город и даты'),
                        Wrap(
                          spacing: 8,
                          runSpacing: 8,
                          children: [
                            for (var i = 0; i < tripCities.length; i++)
                              TmTag(
                                label: tripCities[i].displayName,
                                icon: Icons.place_outlined,
                                selected: i == _cityIndex,
                                onTap: () => setState(() {
                                  _cityIndex = i;
                                  if (!_nameTouched)
                                    _name.text = _suggestedName();
                                }),
                              ),
                          ],
                        ),
                        const SizedBox(height: TmSpace.x4),
                        _TapRow(
                          icon: Icons.calendar_month_rounded,
                          label: 'Даты',
                          value: _range == null
                              ? 'Выберите даты'
                              : formatDateRange(_range!.start, _range!.end),
                          trailing: days == 0 ? null : daysLabel(days),
                          onTap: _pickRange,
                        ),
                        const SizedBox(height: TmSpace.x3),
                        TextFormField(
                          controller: _name,
                          textCapitalization: TextCapitalization.sentences,
                          onChanged: (_) => _nameTouched = true,
                          decoration: const InputDecoration(
                            labelText: 'Название поездки',
                            hintText: 'Зима в Нижнем Новгороде',
                          ),
                          validator: (value) {
                            final v = value?.trim() ?? '';
                            if (v.isEmpty) return 'Придумайте название.';
                            if (v.length > 100)
                              return 'Не длиннее 100 символов.';
                            return null;
                          },
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: TmSpace.x4),
                  TmCard(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const TmSectionLabel('Ваши дни'),
                        Row(
                          children: [
                            Expanded(
                              child: _TapRow(
                                icon: Icons.wb_sunny_outlined,
                                label: 'Начало',
                                value: formatTimeOfDay(_dayStart),
                                onTap: () => _pickTime(start: true),
                              ),
                            ),
                            const SizedBox(width: TmSpace.x3),
                            Expanded(
                              child: _TapRow(
                                icon: Icons.nightlight_outlined,
                                label: 'Конец',
                                value: formatTimeOfDay(_dayEnd),
                                onTap: () => _pickTime(start: false),
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: TmSpace.x3),
                        Text(
                          _dayMinutes <= 0
                              ? 'День должен заканчиваться позже начала.'
                              : '${durationLabel(_dayMinutes)} прогулок в день, с приёмами пищи.',
                          style: Theme.of(context).textTheme.bodySmall,
                        ),
                        const SizedBox(height: TmSpace.x4),
                        const TmSectionLabel('Приёмы пищи'),
                        for (final meal in defaultMeals())
                          _MealRow(
                            meal: meal,
                            enabled: _mealTypes.contains(meal.type),
                            budgetController: _mealBudgets[meal.type]!,
                            onChanged: (value) => setState(() {
                              if (value) {
                                _mealTypes.add(meal.type);
                              } else {
                                _mealTypes.remove(meal.type);
                              }
                            }),
                          ),
                      ],
                    ),
                  ),
                  const SizedBox(height: TmSpace.x4),
                  TmCard(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const TmSectionLabel('Что вам интересно'),
                        Wrap(
                          spacing: 8,
                          runSpacing: 8,
                          children: [
                            for (final interest in interestOptions)
                              TmTag(
                                label: interestLabel(interest),
                                selected: _interests.contains(interest),
                                onTap: () => setState(() {
                                  if (_interests.contains(interest)) {
                                    _interests.remove(interest);
                                  } else {
                                    _interests.add(interest);
                                  }
                                }),
                              ),
                          ],
                        ),
                        const SizedBox(height: TmSpace.x5),
                        TextFormField(
                          controller: _budget,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(
                            labelText: 'Бюджет на человека',
                            suffixText: '₽',
                            helperText: 'На всю поездку, с питанием.',
                          ),
                          validator: (value) {
                            final v = int.tryParse(
                              (value ?? '').replaceAll(' ', ''),
                            );
                            if (v == null || v < 1000)
                              return 'Минимум 1 000 ₽.';
                            if (v > 1000000)
                              return 'Это выше лимита планировщика.';
                            return null;
                          },
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: TmSpace.x6),
                ],
              ),
            ),
          ),
        ),
      ),
      bottomNavigationBar: SafeArea(
        top: false,
        child: Container(
          padding: const EdgeInsets.fromLTRB(
            TmSpace.page,
            TmSpace.x3,
            TmSpace.page,
            TmSpace.x3,
          ),
          decoration: BoxDecoration(
            color: c.surface,
            border: Border(top: BorderSide(color: c.border)),
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(
                      [
                        days == 0 ? 'Даты не выбраны' : daysLabel(days),
                        _city.displayName,
                        '${_interests.length} ${russianPlural(_interests.length, 'интерес', 'интереса', 'интересов')}',
                      ].join(' · '),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ),
                  Text(
                    _budget.text.trim().isEmpty
                        ? ''
                        : '${_budget.text.trim()} ₽',
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                ],
              ),
              const SizedBox(height: TmSpace.x2),
              SizedBox(
                width: double.infinity,
                child: FilledButton(
                  onPressed: _submitting ? null : _submit,
                  child: _submitting
                      ? const TmSpinner()
                      : const Text('Создать поездку'),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _TapRow extends StatelessWidget {
  const _TapRow({
    required this.icon,
    required this.label,
    required this.value,
    required this.onTap,
    this.trailing,
  });

  final IconData icon;
  final String label;
  final String value;
  final VoidCallback onTap;
  final String? trailing;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Material(
      color: c.surface,
      borderRadius: BorderRadius.circular(TmRadius.sm),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(TmRadius.sm),
        child: Container(
          constraints: const BoxConstraints(minHeight: 60),
          padding: const EdgeInsets.symmetric(
            horizontal: TmSpace.x3,
            vertical: TmSpace.x2,
          ),
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(TmRadius.sm),
            border: Border.all(color: c.border),
          ),
          child: Row(
            children: [
              Icon(icon, size: 18, color: c.accentDeep),
              const SizedBox(width: TmSpace.x3),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    TmEyebrow(label),
                    const SizedBox(height: 2),
                    Text(
                      value,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.titleMedium,
                    ),
                  ],
                ),
              ),
              if (trailing != null)
                Text(trailing!, style: Theme.of(context).textTheme.bodySmall),
              const SizedBox(width: 4),
              Icon(Icons.unfold_more_rounded, size: 16, color: c.faint),
            ],
          ),
        ),
      ),
    );
  }
}

class _MealRow extends StatelessWidget {
  const _MealRow({
    required this.meal,
    required this.enabled,
    required this.budgetController,
    required this.onChanged,
  });

  final MealRequirement meal;
  final bool enabled;
  final TextEditingController budgetController;
  final ValueChanged<bool> onChanged;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final reduce = prefersReducedMotion(context);
    return Padding(
      padding: const EdgeInsets.only(bottom: TmSpace.x2),
      child: AnimatedContainer(
        duration: reduce ? Duration.zero : TmDuration.quick,
        padding: const EdgeInsets.all(TmSpace.x3),
        decoration: BoxDecoration(
          color: enabled ? c.sunken.withValues(alpha: 0.6) : Colors.transparent,
          borderRadius: BorderRadius.circular(TmRadius.sm),
          border: Border.all(color: enabled ? c.border : Colors.transparent),
        ),
        child: Row(
          children: [
            Icon(
              switch (meal.type) {
                'breakfast' => Icons.free_breakfast_outlined,
                'lunch' => Icons.lunch_dining_outlined,
                _ => Icons.dinner_dining_outlined,
              },
              size: 20,
              color: enabled ? c.accentDeep : c.faint,
            ),
            const SizedBox(width: TmSpace.x3),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    meal.label,
                    style: Theme.of(context).textTheme.titleSmall
                        ?.copyWith(color: enabled ? c.ink : c.faint),
                  ),
                  Text(
                    '${meal.start} – ${meal.end}',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ],
              ),
            ),
            if (enabled)
              SizedBox(
                width: 92,
                child: TextFormField(
                  controller: budgetController,
                  keyboardType: TextInputType.number,
                  textAlign: TextAlign.end,
                  style: Theme.of(context).textTheme.titleSmall,
                  decoration: const InputDecoration(
                    isDense: true,
                    suffixText: '₽',
                    contentPadding: EdgeInsets.symmetric(
                      horizontal: TmSpace.x2,
                      vertical: 10,
                    ),
                  ),
                  validator: (value) {
                    final v = int.tryParse((value ?? '').trim());
                    if (v == null || v < 0) return '—';
                    return null;
                  },
                ),
              ),
            const SizedBox(width: TmSpace.x1),
            Switch.adaptive(
              value: enabled,
              activeThumbColor: c.accent,
              onChanged: onChanged,
            ),
          ],
        ),
      ),
    );
  }
}
