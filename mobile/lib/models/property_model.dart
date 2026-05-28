class PropertyModel {
  final int id;
  final String title;
  final String location;
  final double pricePerNight;
  final double averageRating;

  const PropertyModel({
    required this.id,
    required this.title,
    required this.location,
    required this.pricePerNight,
    required this.averageRating,
  });

  // fromJson memetakan response API menjadi model terstruktur.
  factory PropertyModel.fromJson(Map<String, dynamic> json) {
    return PropertyModel(
      id: json['id'] ?? 0,
      title: json['title'] ?? '',
      location: json['location'] ?? '',
      pricePerNight: (json['price_per_night'] ?? 0).toDouble(),
      averageRating: (json['average_rating'] ?? 0).toDouble(),
    );
  }
}
