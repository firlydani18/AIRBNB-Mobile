package domain

import "time"

type Role string

const (
	// Daftar role default aplikasi.
	RoleGuest      Role = "guest"
	RoleHost       Role = "host"
	RoleAdmin      Role = "admin"
	RoleSuperAdmin Role = "superadmin"
)

// User menyimpan akun utama aplikasi.
type User struct {
	ID           uint        `gorm:"primaryKey" json:"id"`
	FullName     string      `gorm:"size:120;not null" json:"full_name"`
	Email        string      `gorm:"size:160;uniqueIndex;not null" json:"email"`
	PasswordHash string      `gorm:"size:255;not null" json:"-"`
	Phone        string      `gorm:"size:30" json:"phone"`
	AvatarURL    string      `gorm:"size:255" json:"avatar_url"`
	Role         Role        `gorm:"size:20;default:guest;not null" json:"role"`
	DeletedAt    *time.Time  `gorm:"index" json:"-"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	Settings     UserSetting `gorm:"foreignKey:UserID" json:"settings"`
}

// Property merepresentasikan listing penginapan.
type Property struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	HostID        uint       `gorm:"index;not null" json:"host_id"`
	Title         string     `gorm:"size:160;not null" json:"title"`
	Description   string     `gorm:"type:text;not null" json:"description"`
	Location      string     `gorm:"size:180;index;not null" json:"location"`
	Latitude      float64    `gorm:"type:numeric(10,7)" json:"latitude"`
	Longitude     float64    `gorm:"type:numeric(10,7)" json:"longitude"`
	Category      string     `gorm:"size:30;index;not null" json:"category"`
	PricePerNight float64    `gorm:"type:numeric(12,2);not null" json:"price_per_night"`
	MaxGuest      int        `gorm:"not null" json:"max_guest"`
	BedroomCount  int        `gorm:"not null" json:"bedroom_count"`
	BathroomCount int        `gorm:"not null" json:"bathroom_count"`
	HouseRules    string     `gorm:"type:text" json:"house_rules"`
	Status        string     `gorm:"size:30;default:published;index;not null" json:"status"`
	AverageRating float64    `gorm:"type:numeric(3,2);default:0" json:"average_rating"`
	ReviewCount   int        `gorm:"default:0" json:"review_count"`
	DeletedAt     *time.Time `gorm:"index" json:"-"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Images        []PropertyImage
	Amenities     []Amenity `gorm:"many2many:property_amenities;"`
}

// PropertyImage menyimpan galeri gambar property.
type PropertyImage struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	PropertyID uint      `gorm:"index;not null" json:"property_id"`
	ImageURL   string    `gorm:"size:255;not null" json:"image_url"`
	SortOrder  int       `gorm:"default:0" json:"sort_order"`
	CreatedAt  time.Time `json:"created_at"`
}

// Amenity adalah fasilitas yang bisa dimiliki property.
type Amenity struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:80;uniqueIndex;not null" json:"name"`
	Icon      string    `gorm:"size:80" json:"icon"`
	CreatedAt time.Time `json:"created_at"`
}

// Booking menyimpan transaksi pemesanan user.
type Booking struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	UserID       uint       `gorm:"index;not null" json:"user_id"`
	PropertyID   uint       `gorm:"index;not null" json:"property_id"`
	CheckInDate  time.Time  `gorm:"type:date;not null" json:"check_in_date"`
	CheckOutDate time.Time  `gorm:"type:date;not null" json:"check_out_date"`
	GuestCount   int        `gorm:"not null" json:"guest_count"`
	Nights       int        `gorm:"not null" json:"nights"`
	BaseAmount   float64    `gorm:"type:numeric(12,2);not null" json:"base_amount"`
	CleaningFee  float64    `gorm:"type:numeric(12,2);not null" json:"cleaning_fee"`
	ServiceFee   float64    `gorm:"type:numeric(12,2);not null" json:"service_fee"`
	TotalAmount  float64    `gorm:"type:numeric(12,2);not null" json:"total_amount"`
	Status       string     `gorm:"size:30;default:pending;index;not null" json:"status"`
	DeletedAt    *time.Time `gorm:"index" json:"-"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Property     Property   `gorm:"foreignKey:PropertyID" json:"property"`
}

// Payment menyimpan data pembayaran booking.
type Payment struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	BookingID   uint      `gorm:"uniqueIndex;not null" json:"booking_id"`
	Provider    string    `gorm:"size:60;not null" json:"provider"`
	Status      string    `gorm:"size:30;index;not null" json:"status"`
	ReferenceNo string    `gorm:"size:120;uniqueIndex;not null" json:"reference_no"`
	Amount      float64   `gorm:"type:numeric(12,2);not null" json:"amount"`
	PaidAt      time.Time `json:"paid_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Review menyimpan ulasan user terhadap property.
type Review struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	BookingID  uint       `gorm:"index;not null" json:"booking_id"`
	UserID     uint       `gorm:"index;not null" json:"user_id"`
	PropertyID uint       `gorm:"index;not null" json:"property_id"`
	Rating     int        `gorm:"not null" json:"rating"`
	Comment    string     `gorm:"type:text" json:"comment"`
	HostReply  string     `gorm:"type:text" json:"host_reply"`
	DeletedAt  *time.Time `gorm:"index" json:"-"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Message menyimpan pesan chat antar user.
type Message struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	SenderID   uint      `gorm:"index;not null" json:"sender_id"`
	ReceiverID uint      `gorm:"index;not null" json:"receiver_id"`
	BookingID  uint      `gorm:"index" json:"booking_id"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	ImageURL   string    `gorm:"size:255" json:"image_url"`
	IsRead     bool      `gorm:"default:false" json:"is_read"`
	CreatedAt  time.Time `json:"created_at"`
}

// Notification menyimpan notifikasi in-app.
type Notification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Type      string    `gorm:"size:40;index;not null" json:"type"`
	Title     string    `gorm:"size:140;not null" json:"title"`
	Body      string    `gorm:"type:text;not null" json:"body"`
	IsRead    bool      `gorm:"default:false" json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

// Wishlist menyimpan daftar property favorit user.
type Wishlist struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index;not null" json:"user_id"`
	PropertyID uint      `gorm:"index;not null" json:"property_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// UserSetting menyimpan preferensi notifikasi dan tampilan user.
type UserSetting struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"uniqueIndex;not null" json:"user_id"`
	BookingNotif    bool      `gorm:"default:true" json:"booking_notif"`
	PaymentNotif    bool      `gorm:"default:true" json:"payment_notif"`
	ChatNotif       bool      `gorm:"default:true" json:"chat_notif"`
	MarketingNotif  bool      `gorm:"default:false" json:"marketing_notif"`
	DarkModeEnabled bool      `gorm:"default:false" json:"dark_mode_enabled"`
	PushToken       string    `gorm:"size:255" json:"push_token"`
	UpdatedAt       time.Time `json:"updated_at"`
	CreatedAt       time.Time `json:"created_at"`
}

// BackgroundJob menyimpan status lifecycle job async di queue.
type BackgroundJob struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	IdempotencyKey string     `gorm:"size:160;uniqueIndex;not null" json:"idempotency_key"`
	JobType        string     `gorm:"size:80;index;not null" json:"job_type"`
	QueueName      string     `gorm:"size:80;index;not null" json:"queue_name"`
	Status         string     `gorm:"size:30;index;not null" json:"status"`
	Attempts       int        `gorm:"default:0" json:"attempts"`
	LastError      string     `gorm:"type:text" json:"last_error"`
	Payload        string     `gorm:"type:text" json:"payload"`
	ProcessedAt    *time.Time `json:"processed_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
