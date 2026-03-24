package main

import (
	"fmt"
	"log"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	identitydomain "github.com/97vaibhav/go-betting-app/internal/identity/domain"
	oddsdomain "github.com/97vaibhav/go-betting-app/internal/odds/domain"
	walletdomain "github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	"github.com/97vaibhav/go-betting-app/pkg/config"
	"github.com/97vaibhav/go-betting-app/pkg/database"
	"github.com/97vaibhav/go-betting-app/pkg/id"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	fmt.Println("Starting data seeding...")

	// 1. Load Configs to get DB connection details
	identityCfg, err := config.Load("configs/identity.yaml")
	if err != nil {
		log.Fatalf("failed to load identity config: %v", err)
	}
	walletCfg, err := config.Load("configs/wallet.yaml")
	if err != nil {
		log.Fatalf("failed to load wallet config: %v", err)
	}
	oddsCfg, err := config.Load("configs/odds.yaml")
	if err != nil {
		log.Fatalf("failed to load odds config: %v", err)
	}

	// 2. Connect to Databases
	idDB, err := database.Connect(identityCfg.Database, logger)
	if err != nil {
		log.Fatalf("failed to connect to identity db: %v", err)
	}
	walletDB, err := database.Connect(walletCfg.Database, logger)
	if err != nil {
		log.Fatalf("failed to connect to wallet db: %v", err)
	}
	oddsDB, err := database.Connect(oddsCfg.Database, logger)
	if err != nil {
		log.Fatalf("failed to connect to odds db: %v", err)
	}

	// 3. Seed Users and Wallets
	users := []struct {
		Email    string
		FullName string
		Mobile   string
	}{
		{"admin@betting.com", "System Admin", "+1000000000"},
		{"john.doe@example.com", "John Doe", "+1234567890"},
		{"jane.smith@example.com", "Jane Smith", "+0987654321"},
	}

	for _, u := range users {
		userID := seedUser(idDB, u.Email, u.FullName, u.Mobile, logger)
		seedWallet(walletDB, userID, logger)
	}

	// 4. Seed Odds (Events, Markets, Selections)
	seedFootballData(oddsDB, logger)

	fmt.Println("Seeding completed successfully!")
}

func seedUser(db *gorm.DB, email, fullName, mobile string, logger *zap.Logger) string {
	var user identitydomain.User
	if err := db.Where("email = ?", email).First(&user).Error; err == nil {
		fmt.Printf("User %s already exists\n", email)
		return user.ID
	}

	password := "password123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	userID := id.New()
	user = identitydomain.User{
		ID:           userID,
		Email:        email,
		Mobile:       mobile,
		PasswordHash: string(hash),
		FullName:     fullName,
		DOB:          time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		Country:      "US",
		Currency:     "USD",
		KYCStatus:    identitydomain.KYCStatusVerified,
		IsVerified:   true,
	}

	if err := db.Create(&user).Error; err != nil {
		logger.Error("failed to seed user", zap.String("email", email), zap.Error(err))
	} else {
		fmt.Printf("Seeded user: %s (ID: %s)\n", email, userID)
	}

	return userID
}

func seedWallet(db *gorm.DB, userID string, logger *zap.Logger) {
	var wallet walletdomain.Wallet
	if err := db.Where("user_id = ?", userID).First(&wallet).Error; err == nil {
		fmt.Printf("Wallet for user %s already exists\n", userID)
		return
	}

	wallet = walletdomain.Wallet{
		ID:               id.New(),
		UserID:           userID,
		Currency:         "USD",
		RealBalanceCents: 100000, // $1000.00
		Version:          1,
	}

	if err := db.Create(&wallet).Error; err != nil {
		logger.Error("failed to seed wallet", zap.String("user_id", userID), zap.Error(err))
	} else {
		fmt.Printf("Seeded wallet for user: %s\n", userID)
	}
}

func seedFootballData(db *gorm.DB, logger *zap.Logger) {
	competitions := []string{"Premier League", "La Liga"}
	matches := []struct {
		Home, Away string
		Comp       string
		Status     oddsdomain.EventStatus
		KickOff    time.Time
	}{
		{"Arsenal", "Man City", competitions[0], oddsdomain.EventStatusUpcoming, time.Now().Add(24 * time.Hour)},
		{"Liverpool", "Chelsea", competitions[0], oddsdomain.EventStatusLive, time.Now().Add(-1 * time.Hour)},
		{"Real Madrid", "Barcelona", competitions[1], oddsdomain.EventStatusUpcoming, time.Now().Add(48 * time.Hour)},
		{"Man Utd", "Tottenham", competitions[0], oddsdomain.EventStatusFinished, time.Now().Add(-24 * time.Hour)},
	}

	for _, m := range matches {
		eventID := id.New()
		event := oddsdomain.FootballEvent{
			ID:          eventID,
			HomeTeam:    m.Home,
			AwayTeam:    m.Away,
			Competition: m.Comp,
			KickOffTime: m.KickOff,
			Status:      m.Status,
		}
		if m.Status == oddsdomain.EventStatusFinished {
			event.HomeScore = 2
			event.AwayScore = 1
		}

		if err := db.Create(&event).Error; err != nil {
			logger.Error("failed to seed event", zap.Error(err))
			continue
		}
		fmt.Printf("Seeded event: %s vs %s\n", m.Home, m.Away)

		// Seed Markets
		seedMatchResultMarket(db, eventID, logger)
	}
}

func seedMatchResultMarket(db *gorm.DB, eventID string, logger *zap.Logger) {
	marketID := id.New()
	market := oddsdomain.Market{
		ID:         marketID,
		EventID:    eventID,
		MarketType: "1X2",
		Status:     oddsdomain.MarketStatusOpen,
	}
	if err := db.Create(&market).Error; err != nil {
		logger.Error("failed to seed market", zap.Error(err))
		return
	}

	selections := []struct {
		Name string
		Odds float64
	}{
		{"Home", 2.10},
		{"Draw", 3.40},
		{"Away", 2.80},
	}

	for _, s := range selections {
		selection := oddsdomain.Selection{
			ID:          id.New(),
			MarketID:    marketID,
			Name:        s.Name,
			OddsDecimal: s.Odds,
		}
		db.Create(&selection)
	}
}
