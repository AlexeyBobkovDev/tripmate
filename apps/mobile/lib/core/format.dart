import 'package:material_ui/material_ui.dart';

const _weekdays = [
  'понедельник',
  'вторник',
  'среда',
  'четверг',
  'пятница',
  'суббота',
  'воскресенье',
];

const _weekdaysShort = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'];

const _months = [
  'января',
  'февраля',
  'марта',
  'апреля',
  'мая',
  'июня',
  'июля',
  'августа',
  'сентября',
  'октября',
  'ноября',
  'декабря',
];

const _monthsNom = [
  'Январь',
  'Февраль',
  'Март',
  'Апрель',
  'Май',
  'Июнь',
  'Июль',
  'Август',
  'Сентябрь',
  'Октябрь',
  'Ноябрь',
  'Декабрь',
];

const _monthsShort = [
  'янв',
  'фев',
  'мар',
  'апр',
  'мая',
  'июн',
  'июл',
  'авг',
  'сен',
  'окт',
  'ноя',
  'дек',
];

String weekdayShort(DateTime date) => _weekdaysShort[date.weekday - 1];

String cityDisplayName(String value) => switch (value) {
  'Nizhny Novgorod' => 'Нижний Новгород',
  'Moscow' => 'Москва',
  'Saint Petersburg' => 'Санкт-Петербург',
  _ => value,
};

String weekdayName(DateTime date) => _weekdays[date.weekday - 1];

String monthName(DateTime date) => _months[date.month - 1];

String monthNominative(DateTime date) => _monthsNom[date.month - 1];

String monthShort(DateTime date) => _monthsShort[date.month - 1];

String formatFullDate(DateTime date) =>
    '${weekdayName(date)}, ${date.day} ${monthName(date)}';

String formatShortDate(DateTime date) =>
    '${_weekdaysShort[date.weekday - 1]}, ${date.day} ${monthShort(date)}';

String formatDayMonth(DateTime date) => '${date.day} ${monthShort(date)}';

String russianPlural(int n, String one, String few, String many) {
  final mod100 = n % 100;
  if (mod100 >= 11 && mod100 <= 14) return many;
  switch (n % 10) {
    case 1:
      return one;
    case 2:
    case 3:
    case 4:
      return few;
    default:
      return many;
  }
}

String formatDateRange(DateTime start, DateTime end) {
  if (start.year == end.year &&
      start.month == end.month &&
      start.day == end.day) {
    return '${start.day} ${monthShort(start)} ${start.year}';
  }
  if (start.year == end.year && start.month == end.month) {
    return '${start.day}–${end.day} ${monthShort(start)} ${start.year}';
  }
  if (start.year == end.year) {
    return '${start.day} ${monthShort(start)} – ${end.day} ${monthShort(end)} ${start.year}';
  }
  return '${formatDayMonth(start)} ${start.year} – ${formatDayMonth(end)} ${end.year}';
}

String formatClock(DateTime? time) {
  if (time == null) return '—';
  final local = time.toLocal();
  return '${local.hour.toString().padLeft(2, '0')}:${local.minute.toString().padLeft(2, '0')}';
}

String formatTimeOfDay(TimeOfDay time) =>
    '${time.hour.toString().padLeft(2, '0')}:${time.minute.toString().padLeft(2, '0')}';

TimeOfDay parseClock(
  String value, {
  TimeOfDay fallback = const TimeOfDay(hour: 9, minute: 0),
}) {
  final parts = value.split(':');
  if (parts.length < 2) return fallback;
  final hour = int.tryParse(parts[0]);
  final minute = int.tryParse(parts[1]);
  if (hour == null || minute == null) return fallback;
  return TimeOfDay(hour: hour.clamp(0, 23), minute: minute.clamp(0, 59));
}

String daysLabel(int days) =>
    '$days ${russianPlural(days, 'день', 'дня', 'дней')}';

String durationLabel(int minutes) {
  if (minutes < 60) return '$minutes мин';
  final hours = minutes ~/ 60;
  final rest = minutes % 60;
  final hourWord = russianPlural(hours, 'час', 'часа', 'часов');
  if (rest == 0) return '$hours $hourWord';
  return '$hours $hourWord $rest мин';
}

DateTime dateOnly(DateTime value) =>
    DateTime(value.year, value.month, value.day);

String daysUntilLabel(int days) {
  if (days == 0) return 'Начинается сегодня';
  if (days == 1) return 'Начинается завтра';
  if (days < 0) return 'Поездка прошла';
  return 'Через $days ${russianPlural(days, 'день', 'дня', 'дней')}';
}

String mealLabel(String mealType) {
  switch (mealType) {
    case 'breakfast':
      return 'Завтрак';
    case 'lunch':
      return 'Обед';
    case 'dinner':
      return 'Ужин';
    default:
      return mealType;
  }
}
