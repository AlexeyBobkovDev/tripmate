import 'package:material_ui/material_ui.dart';

import '../../app_scope.dart';
import '../../core/api/api_client.dart';
import '../../core/format.dart';
import '../../core/models/models.dart';
import '../../core/theme/tokens.dart';
import '../../widgets/ui.dart';
import '../profile/server_dialog.dart';

class CreateProfileScreen extends StatefulWidget {
  const CreateProfileScreen({super.key});

  @override
  State<CreateProfileScreen> createState() => CreateProfileScreenState();
}

class CreateProfileScreenState extends State<CreateProfileScreen> {
  final _formKey = GlobalKey<FormState>();
  final _name = TextEditingController();
  final _surname = TextEditingController();
  final _username = TextEditingController();
  final _email = TextEditingController();
  final _phone = TextEditingController(text: '+7');
  final _password = TextEditingController();
  final _description = TextEditingController();

  DateTime? _birthDate;
  bool _obscure = true;
  bool _submitting = false;
  String? _error;
  int _step = 0;

  @override
  void dispose() {
    for (final controller in [
      _name,
      _surname,
      _username,
      _email,
      _phone,
      _password,
      _description,
    ]) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> _pickBirthDate() async {
    final now = DateTime.now();
    final picked = await showDatePicker(
      context: context,
      initialDate: _birthDate ?? DateTime(now.year - 18, now.month, now.day),
      firstDate: DateTime(1920),
      lastDate: now,
      locale: const Locale('ru'),
      helpText: 'Дата рождения',
      cancelText: 'Отмена',
      confirmText: 'Выбрать',
    );
    if (picked != null) setState(() => _birthDate = picked);
  }

  /// Тестовый доступ к дате без системного диалога календаря.
  @visibleForTesting
  void setBirthDateForTest(DateTime date) {
    setState(() => _birthDate = date);
  }

  void _next() {
    FocusScope.of(context).unfocus();
    setState(() => _error = null);
    if (!_formKey.currentState!.validate()) return;
    if (_birthDate == null) {
      setState(() => _error = 'Добавьте дату рождения — по ней планировщик '
          'подбирает темп поездки.');
      return;
    }
    setState(() => _step = 1);
  }

  Future<void> _submit() async {
    FocusScope.of(context).unfocus();
    setState(() => _error = null);
    if (!_formKey.currentState!.validate()) return;
    if (_birthDate == null) {
      setState(() => _step = 0);
      return;
    }

    setState(() => _submitting = true);
    try {
      await AppScope.read(context).createProfile(
        CreateProfileRequest(
          name: _name.text.trim(),
          surname: _surname.text.trim(),
          username: _username.text.trim(),
          birthDate: formatApiDate(_birthDate!),
          email: _email.text.trim(),
          phoneNumber: _phone.text.trim(),
          password: _password.text,
          description: _description.text.trim(),
        ),
      );
      if (!mounted) return;
      Navigator.of(context).popUntil((route) => route.isFirst);
    } on ApiException catch (e) {
      setState(() {
        _error = e.message;
        _submitting = false;
      });
    } catch (e) {
      setState(() {
        _error = 'Не удалось создать профиль. $e';
        _submitting = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final keyboard = MediaQuery.viewInsetsOf(context).bottom;

    final content = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          children: [
            TmEyebrow(_step == 0 ? 'Шаг 1 из 2' : 'Шаг 2 из 2'),
            const Spacer(),
            if (_step == 1)
              TextButton(
                onPressed: _submitting ? null : () => setState(() => _step = 0),
                style: TextButton.styleFrom(padding: EdgeInsets.zero),
                child: const Text('Назад'),
              ),
          ],
        ),
        const SizedBox(height: TmSpace.x2),
        Text(
          _step == 0 ? 'Давайте знакомиться' : 'Как с вами связаться',
          style: Theme.of(context).textTheme.displayMedium?.copyWith(
            fontSize: 30,
            height: 1.1,
          ),
        ),
        const SizedBox(height: TmSpace.x2),
        Text(
          _step == 0
              ? 'Профиль хранит все поездки и планы на подключённом сервере.'
              : 'Почта и телефон нужны для восстановления доступа. '
                    'Вход по паролю пока не открыт.',
          style: Theme.of(context).textTheme.bodySmall?.copyWith(
            color: c.muted,
            height: 1.4,
          ),
        ),
        const SizedBox(height: TmSpace.x4),
        if (_error != null) ...[
          TmErrorBanner(message: _error!),
          const SizedBox(height: TmSpace.x3),
        ],
        if (_step == 0) ..._basicsStep(context) else ..._contactsStep(context),
      ],
    );

    return Scaffold(
      appBar: AppBar(
        leading: IconButton(
          tooltip: 'Назад',
          icon: const Icon(Icons.arrow_back_rounded),
          onPressed: () =>
              _step == 0 ? Navigator.of(context).maybePop() : setState(() => _step = 0),
        ),
        title: const TmEyebrow('Новый профиль'),
      ),
      body: SafeArea(
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 560),
            child: Form(
              key: _formKey,
              child: LayoutBuilder(
                builder: (context, constraints) {
                  final needsScroll =
                      keyboard > 0 || constraints.maxHeight < 470;
                  final padded = Padding(
                    padding: EdgeInsets.fromLTRB(
                      TmSpace.page,
                      TmSpace.x3,
                      TmSpace.page,
                      TmSpace.x4,
                    ),
                    child: content,
                  );
                  if (!needsScroll) {
                    return Column(
                      children: [
                        Flexible(child: SingleChildScrollView(child: padded)),
                        Padding(
                          padding: const EdgeInsets.fromLTRB(
                            TmSpace.page,
                            0,
                            TmSpace.page,
                            TmSpace.x3,
                          ),
                          child: _primaryAction(),
                        ),
                      ],
                    );
                  }
                  return SingleChildScrollView(
                    padding: EdgeInsets.only(bottom: keyboard),
                    child: Column(
                      children: [
                        padded,
                        Padding(
                          padding: const EdgeInsets.fromLTRB(
                            TmSpace.page,
                            0,
                            TmSpace.page,
                            TmSpace.x3,
                          ),
                          child: _primaryAction(),
                        ),
                      ],
                    ),
                  );
                },
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _primaryAction() {
    return SizedBox(
      width: double.infinity,
      child: FilledButton(
        onPressed: _submitting
            ? null
            : (_step == 0 ? _next : _submit),
        child: _submitting
            ? const TmSpinner()
            : Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Flexible(
                    child: Text(
                      _step == 0 ? 'Далее' : 'Создать профиль',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  const SizedBox(width: TmSpace.x2),
                  const Icon(Icons.arrow_forward_rounded, size: 18),
                ],
              ),
      ),
    );
  }

  List<Widget> _basicsStep(BuildContext context) {
    final c = context.colors;
    return [
      TmCard(
        padding: const EdgeInsets.all(TmSpace.x4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const TmSectionLabel('Основное'),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: TextFormField(
                    controller: _name,
                    textCapitalization: TextCapitalization.words,
                    textInputAction: TextInputAction.next,
                    decoration: const InputDecoration(
                      labelText: 'Имя',
                      hintText: 'Алексей',
                    ),
                    validator: _cyrillicNameValidator,
                  ),
                ),
                const SizedBox(width: TmSpace.x3),
                Expanded(
                  child: TextFormField(
                    controller: _surname,
                    textCapitalization: TextCapitalization.words,
                    textInputAction: TextInputAction.next,
                    decoration: const InputDecoration(
                      labelText: 'Фамилия',
                      hintText: 'Бобков',
                    ),
                    validator: _cyrillicNameValidator,
                  ),
                ),
              ],
            ),
            const SizedBox(height: TmSpace.x3),
            TextFormField(
              controller: _username,
              textInputAction: TextInputAction.done,
              autocorrect: false,
              decoration: const InputDecoration(
                labelText: 'Никнейм',
                hintText: 'alexey_trips',
                prefixText: '@',
              ),
              validator: (value) {
                final v = value?.trim() ?? '';
                if (v.isEmpty) return 'Придумайте никнейм.';
                if (v.length > 100) return 'Не длиннее 100 символов.';
                if (v.contains(' ')) return 'Без пробелов.';
                return null;
              },
            ),
            const SizedBox(height: TmSpace.x4),
            // Метка живёт над полем, а не плавает внутри: так она не может
            // наложиться на значение ни при каком масштабе текста — тот же
            // приём, что в Airbnb и Booking.com.
            Text(
              'Дата рождения',
              style: Theme.of(context).textTheme.labelMedium?.copyWith(
                color: c.muted,
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(height: TmSpace.x1),
            InkWell(
              onTap: _pickBirthDate,
              borderRadius: BorderRadius.circular(TmRadius.sm),
              child: Container(
                key: const Key('birth-date-field'),
                constraints: const BoxConstraints(minHeight: 48),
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
                    Expanded(
                      child: Text(
                        key: const Key('birth-date-value'),
                        _birthDate == null
                            ? 'Выберите дату'
                            : '${_birthDate!.day} ${monthName(_birthDate!)} '
                                '${_birthDate!.year}',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.bodyMedium
                            ?.copyWith(color: _birthDate == null ? c.faint : c.ink),
                      ),
                    ),
                    const SizedBox(width: TmSpace.x2),
                    Icon(
                      Icons.calendar_today_rounded,
                      size: 18,
                      color: c.muted,
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    ];
  }

  List<Widget> _contactsStep(BuildContext context) {
    final c = context.colors;
    return [
      TmCard(
        padding: const EdgeInsets.all(TmSpace.x4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const TmSectionLabel('Связь и вход'),
            TextFormField(
              controller: _email,
              keyboardType: TextInputType.emailAddress,
              autocorrect: false,
              textInputAction: TextInputAction.next,
              decoration: const InputDecoration(
                labelText: 'Почта',
                hintText: 'you@example.com',
              ),
              validator: (value) {
                final v = value?.trim() ?? '';
                if (v.isEmpty) return 'Укажите почту.';
                if (!RegExp(r'^[^@\s]+@[^@\s]+\.[^@\s]+$').hasMatch(v)) {
                  return 'Похоже, адрес неполный.';
                }
                return null;
              },
            ),
            const SizedBox(height: TmSpace.x3),
            TextFormField(
              controller: _phone,
              keyboardType: TextInputType.phone,
              textInputAction: TextInputAction.next,
              decoration: const InputDecoration(
                labelText: 'Телефон',
                hintText: '+7 999 074 69 78',
              ),
              validator: (value) {
                final v = (value ?? '').replaceAll(' ', '');
                if (!RegExp(r'^\+[1-9]\d{7,14}$').hasMatch(v)) {
                  return 'Формат: +79990746978.';
                }
                return null;
              },
            ),
            const SizedBox(height: TmSpace.x3),
            TextFormField(
              controller: _password,
              obscureText: _obscure,
              textInputAction: TextInputAction.done,
              onFieldSubmitted: (_) => _submit(),
              decoration: InputDecoration(
                labelText: 'Пароль',
                helperText: 'Минимум 8 символов.',
                suffixIcon: IconButton(
                  tooltip: _obscure ? 'Показать пароль' : 'Скрыть пароль',
                  icon: Icon(
                    _obscure
                        ? Icons.visibility_outlined
                        : Icons.visibility_off_outlined,
                    size: 20,
                  ),
                  onPressed: () => setState(() => _obscure = !_obscure),
                ),
              ),
              validator: (value) {
                if ((value ?? '').length < 8) return 'Минимум 8 символов.';
                return null;
              },
            ),
            const SizedBox(height: TmSpace.x3),
            TextFormField(
              controller: _description,
              minLines: 2,
              maxLines: 3,
              maxLength: 1000,
              textCapitalization: TextCapitalization.sentences,
              decoration: const InputDecoration(
                labelText: 'О себе (необязательно)',
                hintText: 'Люблю долгие прогулки, старые храмы и хороший кофе.',
                alignLabelWithHint: true,
                counterText: '',
              ),
            ),
          ],
        ),
      ),
      const SizedBox(height: TmSpace.x2),
      Center(
        child: TextButton.icon(
          onPressed: () => showServerAddressDialog(context),
          icon: Icon(Icons.dns_outlined, size: 16, color: c.faint),
          label: Text(
            AppScope.of(context).baseUrl,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: c.faint,
            ),
          ),
        ),
      ),
    ];
  }

  /// Кириллица, латиница, дефис и пробел: имена вроде «Анна-Мария»
  /// и латинский паспортный вариант оба допустимы.
  String? _cyrillicNameValidator(String? value) {
    final v = value?.trim() ?? '';
    if (v.isEmpty) return 'Обязательное поле.';
    if (v.length > 50) return 'Не длиннее 50 символов.';
    if (!RegExp(r"^[A-Za-zА-Яа-яЁё][A-Za-zА-Яа-яЁё\s'-]*$").hasMatch(v)) {
      return 'Только буквы, дефис и пробел.';
    }
    return null;
  }
}
