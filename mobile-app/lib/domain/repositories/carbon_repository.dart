import '../entities/activity.dart';

abstract class CarbonRepository {
  Future<List<Activity>> getActivities(String userId);
  Future<void> recordActivity(Activity activity);
}
