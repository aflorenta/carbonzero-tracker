class Activity {
  final String? id;
  final String userId;
  final String type;
  final double distance;
  final double? co2Emissions;
  final DateTime? timestamp;

  const Activity({
    this.id,
    required this.userId,
    required this.type,
    required this.distance,
    this.co2Emissions,
    this.timestamp,
  });

  Activity copyWith({
    String? id,
    String? userId,
    String? type,
    double? distance,
    double? co2Emissions,
    DateTime? timestamp,
  }) {
    return Activity(
      id: id ?? this.id,
      userId: userId ?? this.userId,
      type: type ?? this.type,
      distance: distance ?? this.distance,
      co2Emissions: co2Emissions ?? this.co2Emissions,
      timestamp: timestamp ?? this.timestamp,
    );
  }
}
