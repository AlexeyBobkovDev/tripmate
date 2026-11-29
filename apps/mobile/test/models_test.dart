import 'package:flutter_test/flutter_test.dart';
import 'package:tripmate/core/format.dart';
import 'package:tripmate/core/models/models.dart';

void main() {
  group('Trip parsing', () {
    test('reads a tagged trip payload', () {
      final trip = Trip.fromJson({
        'id': 4,
        'owner_id': 2,
        'version': 3,
        'name': 'Winter weekend',
        'planning_area': 'Nizhny Novgorod',
        'start_location': {'latitude': 56.3269, 'longitude': 44.0059},
        'start_date': '2026-12-25T00:00:00Z',
        'end_date': '2026-12-27T00:00:00Z',
        'daily_schedule': {'start_time': '09:00', 'end_time': '21:00'},
        'meal_requirements': [
          {
            'meal_type': 'lunch',
            'window': {'start': '13:00', 'end': '15:00'},
            'duration_minutes': 5400000000000,
            'budget': {'amount_minor_units': 120000, 'currency': 'RUB'},
          },
        ],
        'budget': {'amount_minor_units': 1500000, 'currency': 'RUB'},
        'interests': ['history', 'food'],
        'time_zone': 'Europe/Moscow',
      });

      expect(trip.id, 4);
      expect(trip.ownerId, 2);
      expect(trip.name, 'Winter weekend');
      expect(trip.dayCount, 3);
      expect(trip.coordinates.latitude, closeTo(56.3269, 1e-9));
      expect(trip.schedule.startTime, '09:00');
      expect(trip.meals.single.type, 'lunch');
      expect(trip.meals.single.durationMinutes, 90);
      expect(trip.meals.single.budget.formatted, '1 200 ₽');
      expect(trip.interests, ['history', 'food']);
      expect(trip.isPast, isFalse);
    });

    test('tolerates Go field casing and missing optionals', () {
      final trip = Trip.fromJson({
        'ID': 9,
        'OwnerID': 1,
        'Name': 'Old trip',
        'PlanningArea': 'Moscow',
        'StartDate': '2020-01-01',
        'EndDate': '2020-01-02',
        'StartLocation': {'Latitude': 55.75, 'Longitude': 37.61},
      });

      expect(trip.id, 9);
      expect(trip.dayCount, 2);
      expect(trip.meals, isEmpty);
      expect(trip.budget.amountMinorUnits, 0);
      expect(trip.isPast, isTrue);
    });

    test('list parser survives a non-list body', () {
      expect(Trip.listFromJson(null), isEmpty);
      expect(Trip.listFromJson({'items': []}), isEmpty);
    });
  });

  group('Route parsing', () {
    test('reads untagged nested stops and legs', () {
      final plan = RoutePlan.fromJson({
        'id': 3,
        'trip_id': 4,
        'trip_version': 1,
        'version': 2,
        'status': 'generated',
        'days': [
          {
            'id': 7,
            'day_number': 1,
            'date': '2026-12-25T00:00:00Z',
            'Stops': [
              {
                'id': 11,
                'place_id': 90,
                'position': 1,
                'name': 'The Kremlin',
                'description': 'Stone walls above the river.',
                'address': 'Kremlin, Nizhny Novgorod',
                'categories': ['historical_site', 'architecture'],
                'interests': ['history'],
                'coordinates': {'latitude': 56.32, 'longitude': 44.0},
                'visit_duration_minutes': 90,
                'arrival_time': '2026-12-25T09:00:00Z',
                'departure_time': '2026-12-25T10:30:00Z',
                'OpeningHours': [
                  {'OpensAt': 540, 'ClosesAt': 1200},
                ],
              },
              {
                'id': 12,
                'place_id': 91,
                'position': 2,
                'name': 'Chkalov Stairs',
                'categories': ['monument'],
                'visit_duration_minutes': 30,
              },
            ],
            'Legs': [
              {
                'id': 1,
                'from_stop_id': 11,
                'to_stop_id': 12,
                'travel_mode': 'walking',
                'distance': 850,
                'duration': 720000000000,
              },
            ],
          },
        ],
      });

      expect(plan.days, hasLength(1));
      final day = plan.days.single;
      expect(day.stops, hasLength(2));
      expect(day.stops.first.name, 'The Kremlin');
      expect(day.stops.first.openingHours.single.label, '09:00 – 20:00');
      expect(day.stops.first.categories, contains('architecture'));
      expect(day.legAfter(day.stops.first)?.durationMinutes, 12);
      expect(day.legAfter(day.stops.first)?.label, '12 мин пешком · 850 м');
      expect(day.totalMinutes, 90 + 30 + 12);
      expect(day.totalDistanceMeters, 850);
      expect(plan.stopCount, 2);
    });

    test('duration accepts nanoseconds and plain minutes', () {
      expect(durationToMinutes(60000000000), 1);
      expect(durationToMinutes(5400000000000), 90);
      expect(durationToMinutes(15), 15);
      expect(durationToMinutes(null), 0);
      expect(durationToMinutes('90'), 90);
    });
  });

  group('Money and dates', () {
    test('formats rubles with grouped thousands', () {
      expect(formatMoney(1500000), '15 000 ₽');
      expect(formatMoney(50000), '500 ₽');
      expect(formatMoney(0), '0 ₽');
      expect(formatMoney(123456789), '1 234 568 ₽');
    });

    test('API dates are ISO day strings', () {
      expect(formatApiDate(DateTime(2026, 12, 5)), '2026-12-05');
      expect(formatApiDate(DateTime(2027, 1, 25)), '2027-01-25');
    });

    test('range label collapses a shared month', () {
      final start = DateTime(2026, 12, 25);
      final end = DateTime(2026, 12, 27);
      expect(formatDateRange(start, end), '25–27 дек 2026');
    });

    test('a one-day trip is not shown as a range', () {
      final day = DateTime(2026, 12, 5);
      expect(formatDateRange(day, day), '5 дек 2026');
    });
  });

  group('TripDraft', () {
    test('serialises the exact keys the backend expects', () {
      final draft = TripDraft(
        name: 'Winter in Nizhny',
        city: tripCities.first,
        startDate: DateTime(2026, 12, 25),
        endDate: DateTime(2026, 12, 27),
        scheduleStart: '09:00',
        scheduleEnd: '21:00',
        meals: defaultMeals(),
        budgetMinorUnits: 1500000,
        interests: const ['history'],
      );

      final json = draft.toJson();
      expect(json['planning_area'], 'Nizhny Novgorod');
      expect(json['start_date'], '2026-12-25');
      expect(json['end_date'], '2026-12-27');
      expect((json['start_location'] as Map)['latitude'], 56.3269);
      expect((json['daily_schedule'] as Map)['end_time'], '21:00');
      expect(
        (json['meal_requirements'] as List).first,
        containsPair('meal_type', 'breakfast'),
      );
      expect((json['budget'] as Map)['amount_minor_units'], 1500000);
      expect(json['interests'], ['history']);
      expect(json['time_zone'], 'Europe/Moscow');
    });
  });
}
