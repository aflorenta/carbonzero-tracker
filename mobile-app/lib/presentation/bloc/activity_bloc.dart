import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:equatable/equatable.dart';
import '../../domain/entities/activity.dart';
import '../../domain/usecases/record_activity_usecase.dart';

// Events
abstract class ActivityEvent extends Equatable {
  const ActivityEvent();
  @override
  List<Object> get props => [];
}

class RecordActivityEvent extends ActivityEvent {
  final Activity activity;
  const RecordActivityEvent(this.activity);
  @override
  List<Object> get props => [activity];
}

// States
abstract class ActivityState extends Equatable {
  const ActivityState();
  @override
  List<Object> get props => [];
}

class ActivityInitial extends ActivityState {}
class ActivityLoading extends ActivityState {}
class ActivityRecorded extends ActivityState {}
class ActivityError extends ActivityState {
  final String message;
  const ActivityError(this.message);
  @override
  List<Object> get props => [message];
}

// BLoC
class ActivityBloc extends Bloc<ActivityEvent, ActivityState> {
  final RecordActivityUseCase recordActivity;

  ActivityBloc({required this.recordActivity}) : super(ActivityInitial()) {
    on<RecordActivityEvent>(_onRecordActivity);
  }

  Future<void> _onRecordActivity(
    RecordActivityEvent event,
    Emitter<ActivityState> emit,
  ) async {
    emit(ActivityLoading());
    try {
      await recordActivity.execute(event.activity);
      emit(ActivityRecorded());
    } catch (e) {
      emit(ActivityError(e.toString()));
    }
  }
}
