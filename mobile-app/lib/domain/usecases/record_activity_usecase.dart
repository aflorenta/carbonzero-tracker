import '../entities/activity.dart';
import '../repositories/carbon_repository.dart';

class RecordActivityUseCase {
  final CarbonRepository repository;

  RecordActivityUseCase(this.repository);

  Future<void> execute(Activity activity) {
    return repository.recordActivity(activity);
  }
}
