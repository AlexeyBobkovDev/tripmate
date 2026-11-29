import 'package:flutter_test/flutter_test.dart';
import 'package:tripmate/core/format.dart';
import 'package:tripmate/core/models/models.dart';

import 'support/fixtures.dart';

void main() {
  group('Trip getters', () {
    test('subtitle pairs the city with the dates', () {
      final trip = Trip.fromJson(
        tripJson(startDate: DateTime(2026, 12, 5), endDate: DateTime(2026, 12, 7)),
      );
      expect(trip.subtitle, 'Нижний Новгород · 5–7 дек 2026');
    });

    test('subtitle drops the city the title already names', () {
      final trip = Trip.fromJson(
        tripJson(
          name: 'Нижний Новгород в декабре',
          startDate: DateTime(2026, 12, 5),
          endDate: DateTime(2026, 12, 7),
        ),
      );
      expect(trip.subtitle, '5–7 дек 2026');
    });

    test('dayCount counts both ends', () {
      expect(
        Trip.fromJson(
          tripJson(startDate: DateTime(2026, 12, 5), endDate: DateTime(2026, 12, 5)),
        ).dayCount,
        1,
      );
      expect(
        Trip.fromJson(
          tripJson(startDate: DateTime(2026, 12, 5), endDate: DateTime(2026, 12, 7)),
        ).dayCount,
        3,
      );
    });

    test('dayCount never falls below one when dates are reversed', () {
      expect(
        Trip.fromJson(
          tripJson(startDate: DateTime(2026, 12, 7), endDate: DateTime(2026, 12, 5)),
        ).dayCount,
        1,
      );
    });

    test('isActive is true only while today is inside the range', () {
      final today = dateOnly(DateTime.now());
      final current = Trip.fromJson(
        tripJson(
          startDate: today.subtract(const Duration(days: 1)),
          endDate: today.add(const Duration(days: 1)),
        ),
      );
      final future = Trip.fromJson(
        tripJson(
          startDate: today.add(const Duration(days: 5)),
          endDate: today.add(const Duration(days: 6)),
        ),
      );
      expect(current.isActive, isTrue);
      expect(future.isActive, isFalse);
      expect(current.isPast, isFalse);
      expect(future.isPast, isFalse);
    });

    test('a trip that ended two days ago is past', () {
      final trip = Trip.fromJson(
        tripJson(
          startDate: DateTime(2020, 1, 1),
          endDate: DateTime(2020, 1, 2),
        ),
      );
      expect(trip.isPast, isTrue);
      expect(trip.isActive, isFalse);
      expect(trip.daysUntilStart, isNull);
    });

    test('daysUntilStart counts calendar days ahead', () {
      final today = dateOnly(DateTime.now());
      final trip = Trip.fromJson(
        tripJson(
          startDate: today.add(const Duration(days: 4)),
          endDate: today.add(const Duration(days: 6)),
        ),
      );
      expect(trip.daysUntilStart, 4);
    });

    test('a trip without a name gets a readable default', () {
      final json = tripJson()..remove('name');
      expect(Trip.fromJson(json).name, 'Поездка без названия');
    });

    test('a missing end date falls back to the start date', () {
      final json = tripJson(startDate: DateTime(2026, 12, 5))
        ..remove('end_date');
      final trip = Trip.fromJson(json);
      expect(trip.endDate, trip.startDate);
    });
  });

  group('UserProfile', () {
    test('joins name and surname', () {
      final user = UserProfile.fromJson(userJson());
      expect(user.fullName, 'Алексей Бобков');
      expect(user.initials, 'АБ');
    });

    test('survives a partial profile', () {
      final user = UserProfile.fromJson({'id': 3, 'name': 'Алексей'});
      expect(user.fullName, 'Алексей');
      expect(user.initials, 'А');
      expect(UserProfile.fromJson({'id': 3}).initials, '?');
    });

    test('round-trips through JSON', () {
      final user = UserProfile.fromJson(userJson(id: 9));
      final copy = UserProfile.fromJson(user.toJson());
      expect(copy.id, 9);
      expect(copy.toJson(), user.toJson());
    });
  });

  group('OpeningHours', () {
    test('renders the opening window', () {
      final hours = OpeningHours.fromJson({'opens_at': 600, 'closes_at': 1080});
      expect(hours.label, '10:00 – 18:00');
    });

    test('says the time varies when the range is impossible', () {
      final hours = OpeningHours.fromJson({'opens_at': -1, 'closes_at': 2000});
      expect(hours.label, 'Время меняется');
    });
  });

  group('RoutePlan', () {
    test('leg label shows minutes and metres for a short walk', () {
      final leg = RouteLeg.fromJson(legJson(distanceMeters: 850, durationMinutes: 12));
      expect(leg.label, '12 мин пешком · 850 м');
    });

    test('leg label switches to kilometres', () {
      final leg = RouteLeg.fromJson(legJson(distanceMeters: 2350, durationMinutes: 30));
      expect(leg.label, '30 мин пешком · 2.4 км');
    });

    test('leg duration reads Go nanoseconds and plain minutes', () {
      expect(
        RouteLeg.fromJson({'duration': 12 * 60 * 1000000000}).durationMinutes,
        12,
      );
      expect(RouteLeg.fromJson({'duration': 12}).durationMinutes, 12);
    });

    test('day totals add visits, legs and distances', () {
      final plan = RoutePlan.fromJson(routeJson());
      final day = plan.days.single;
      // Two 60-minute visits, one 12-minute walk between them.
      expect(day.totalMinutes, 132);
      expect(day.totalDistanceMeters, 850);
      expect(day.legAfter(day.stops.first)!.toStopId, 2);
      expect(day.legAfter(day.stops.last), isNull);
    });

    test('counts stops across every day', () {
      final plan = RoutePlan.fromJson(
        routeJson(
          days: [
            dayJson(),
            dayJson(id: 2, dayNumber: 2, date: '2026-12-06'),
          ],
        ),
      );
      expect(plan.stopCount, 4);
      expect(plan.status, 'generated');
    });

    test('listFromJson ignores payloads that are not lists', () {
      expect(RoutePlan.listFromJson(null), isEmpty);
      expect(RoutePlan.listFromJson({'days': []}), isEmpty);
      expect(RoutePlan.listFromJson([routeJson()]), hasLength(1));
    });

    test('a stop keeps its contacts and hours', () {
      final stop = RouteStop.fromJson(stopJson());
      expect(stop.name, 'Нижегородский кремль');
      expect(stop.websiteUrl, 'https://nn-kremlin.ru');
      expect(stop.phone, '+7 831 000-00-00');
      expect(stop.openingHours.single.label, '10:00 – 18:00');
      expect(stop.arrival, isNotNull);
      expect(stop.categories, contains('historical_site'));
    });
  });

  group('labels', () {
    test('categoryLabel translates known tags and prettifies the rest', () {
      expect(categoryLabel('museum'), 'Музей');
      expect(categoryLabel('observation_deck'), 'Смотровая площадка');
      expect(categoryLabel('boat_station'), 'boat station');
    });

    test('interestLabel translates the four product interests', () {
      expect(interestLabel('history'), 'История');
      expect(interestLabel('nature'), 'Природа');
      expect(interestLabel('food'), 'Еда');
      expect(interestLabel('architecture'), 'Архитектура');
      expect(interestLabel('shopping'), 'shopping');
    });

    test('City.displayName matches the format helper', () {
      for (final city in tripCities) {
        expect(city.displayName, cityDisplayName(city.name));
      }
    });
  });

  group('TripDraft', () {
    test('serialises the backend contract', () {
      final city = tripCities.first;
      final draft = TripDraft(
        name: 'Выходные в Нижнем',
        city: city,
        startDate: DateTime(2026, 12, 5),
        endDate: DateTime(2026, 12, 7),
        scheduleStart: '09:00',
        scheduleEnd: '21:00',
        meals: defaultMeals(),
        budgetMinorUnits: 1500000,
        interests: const ['history', 'food'],
      );
      final json = draft.toJson();
      expect(json['planning_area'], 'Nizhny Novgorod');
      expect(json['start_date'], '2026-12-05');
      expect(json['time_zone'], 'Europe/Moscow');
      expect(json['budget'], {'amount_minor_units': 1500000, 'currency': 'RUB'});
      expect(json['meal_requirements'], hasLength(3));
      expect(
        (json['start_location'] as Map)['latitude'],
        city.latitude,
      );

      final trip = Trip.fromJson({...tripJson(), ...json});
      expect(trip.dayCount, 3);
      expect(trip.meals.map((m) => m.label), ['Завтрак', 'Обед', 'Ужин']);
    });

    test('defaultMeals covers the day and parses back', () {
      final meals = defaultMeals();
      expect(meals.map((m) => m.type), ['breakfast', 'lunch', 'dinner']);
      for (final meal in meals) {
        expect(MealRequirement.fromJson(meal.toJson()).type, meal.type);
        expect(parseClock(meal.start).hour, lessThan(parseClock(meal.end).hour));
      }
    });
  });

  group('money', () {
    test('formatGrouped splits thousands and keeps the sign', () {
      expect(formatGrouped(0), '0');
      expect(formatGrouped(999), '999');
      expect(formatGrouped(1000), '1 000');
      expect(formatGrouped(1500000), '1 500 000');
      expect(formatGrouped(-1234), '−1 234');
    });

    test('formatMoney rounds minor units and adds the symbol', () {
      expect(formatMoney(1500000), '15 000 ₽');
      expect(formatMoney(50), '1 ₽');
      expect(formatMoney(123456, 'USD'), '1 235 USD');
    });

    test('Money round-trips through JSON', () {
      final money = Money.fromJson({'amount_minor_units': 250000, 'currency': 'RUB'});
      expect(money.amountMinorUnits, 250000);
      expect(Money.fromJson(money.toJson()).currency, 'RUB');
    });
  });

  group('formatApiDate', () {
    test('zero-pads every part', () {
      expect(formatApiDate(DateTime(2026, 1, 2)), '2026-01-02');
      expect(formatApiDate(DateTime(999, 11, 30)), '0999-11-30');
    });
  });
}
