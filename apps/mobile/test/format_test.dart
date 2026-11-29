import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:tripmate/core/format.dart';

void main() {
  group('city names', () {
    test('translates the cities the planner knows', () {
      expect(cityDisplayName('Nizhny Novgorod'), 'Нижний Новгород');
      expect(cityDisplayName('Moscow'), 'Москва');
      expect(cityDisplayName('Saint Petersburg'), 'Санкт-Петербург');
    });

    test('passes an unknown city through unchanged', () {
      expect(cityDisplayName('Kazan'), 'Kazan');
      expect(cityDisplayName(''), '');
    });
  });

  group('calendar words', () {
    // 5 December 2026 is a Saturday.
    final date = DateTime(2026, 12, 5);

    test('names the weekday', () {
      expect(weekdayName(date), 'суббота');
      expect(weekdayShort(date), 'Сб');
    });

    test('names the month in both cases', () {
      expect(monthName(date), 'декабря');
      expect(monthNominative(date), 'Декабрь');
      expect(monthShort(date), 'дек');
    });

    test('formats full and short dates', () {
      expect(formatFullDate(date), 'суббота, 5 декабря');
      expect(formatShortDate(date), 'Сб, 5 дек');
      expect(formatDayMonth(date), '5 дек');
    });

    test('covers all seven weekdays and twelve months', () {
      final weekdays = <String>{};
      final months = <String>{};
      for (var day = 0; day < 7; day++) {
        weekdays.add(weekdayName(DateTime(2026, 12, 7 + day)));
      }
      for (var month = 1; month <= 12; month++) {
        months.add(monthName(DateTime(2026, month, 1)));
      }
      expect(weekdays, hasLength(7));
      expect(months, hasLength(12));
      expect(months, contains('мая'));
    });
  });

  group('date ranges', () {
    test('a single day prints one date', () {
      expect(
        formatDateRange(DateTime(2026, 12, 5), DateTime(2026, 12, 5)),
        '5 дек 2026',
      );
    });

    test('days in one month share the month', () {
      expect(
        formatDateRange(DateTime(2026, 12, 5), DateTime(2026, 12, 7)),
        '5–7 дек 2026',
      );
    });

    test('days across months keep both months', () {
      expect(
        formatDateRange(DateTime(2026, 12, 30), DateTime(2027, 1, 2)),
        '30 дек 2026 – 2 янв 2027',
      );
    });

    test('days in one year across months keep both months', () {
      expect(
        formatDateRange(DateTime(2026, 1, 30), DateTime(2026, 2, 2)),
        '30 янв – 2 фев 2026',
      );
    });
  });

  group('russianPlural', () {
    test('picks the form from the last two digits', () {
      const forms = ['поездка', 'поездки', 'поездок'];
      String plural(int n) => russianPlural(n, forms[0], forms[1], forms[2]);

      expect(plural(1), 'поездка');
      expect(plural(21), 'поездка');
      expect(plural(101), 'поездка');
      expect(plural(2), 'поездки');
      expect(plural(4), 'поездки');
      expect(plural(23), 'поездки');
      expect(plural(0), 'поездок');
      expect(plural(5), 'поездок');
      expect(plural(11), 'поездок');
      expect(plural(12), 'поездок');
      expect(plural(14), 'поездок');
      expect(plural(111), 'поездок');
      expect(plural(1000), 'поездок');
    });
  });

  group('clock', () {
    test('pads hours and minutes', () {
      expect(formatTimeOfDay(const TimeOfDay(hour: 9, minute: 5)), '09:05');
      expect(formatTimeOfDay(const TimeOfDay(hour: 21, minute: 0)), '21:00');
    });

    test('formats a nullable DateTime', () {
      expect(formatClock(null), '—');
      final clock = formatClock(DateTime(2026, 12, 5, 7, 3));
      expect(clock, '07:03');
    });

    test('parses HH:mm and clamps out-of-range values', () {
      expect(parseClock('18:45'), const TimeOfDay(hour: 18, minute: 45));
      expect(parseClock('25:99'), const TimeOfDay(hour: 23, minute: 59));
    });

    test('falls back on malformed input', () {
      const fallback = TimeOfDay(hour: 7, minute: 30);
      expect(parseClock('18', fallback: fallback), fallback);
      expect(parseClock('18:xx', fallback: fallback), fallback);
      expect(parseClock('', fallback: fallback), fallback);
    });
  });

  group('durations', () {
    test('daysLabel pluralises around 11–14', () {
      expect(daysLabel(1), '1 день');
      expect(daysLabel(2), '2 дня');
      expect(daysLabel(5), '5 дней');
      expect(daysLabel(11), '11 дней');
      expect(daysLabel(21), '21 день');
    });

    test('durationLabel keeps minutes under an hour', () {
      expect(durationLabel(0), '0 мин');
      expect(durationLabel(45), '45 мин');
    });

    test('durationLabel splits hours and minutes', () {
      expect(durationLabel(60), '1 час');
      expect(durationLabel(90), '1 час 30 мин');
      expect(durationLabel(120), '2 часа');
      expect(durationLabel(300), '5 часов');
      expect(durationLabel(125), '2 часа 5 мин');
    });
  });

  test('daysUntilLabel speaks about the start', () {
    expect(daysUntilLabel(0), 'Начинается сегодня');
    expect(daysUntilLabel(1), 'Начинается завтра');
    expect(daysUntilLabel(-1), 'Поездка прошла');
    expect(daysUntilLabel(3), 'Через 3 дня');
    expect(daysUntilLabel(12), 'Через 12 дней');
  });

  test('mealLabel translates known meals and passes others through', () {
    expect(mealLabel('breakfast'), 'Завтрак');
    expect(mealLabel('lunch'), 'Обед');
    expect(mealLabel('dinner'), 'Ужин');
    expect(mealLabel('brunch'), 'brunch');
  });

  test('dateOnly drops the time', () {
    expect(
      dateOnly(DateTime(2026, 12, 5, 23, 59, 59)),
      DateTime(2026, 12, 5),
    );
  });
}
