package entities

import (
	"log"
	"time"

	"github.com/akifkadioglu/starter/app/shared"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	Base
	CitizenID        string     `gorm:"-" json:"citizen_id,omitempty"`
	HashedCitizenID  string     `gorm:"column:hashed_citizen_id;" json:"hashed_citizen_id,omitempty"`
	CryptedCitizenID string     `gorm:"column:crypted_citizen_id;" json:"crypted_citizen_id,omitempty"`
	Name             string     `gorm:"column:name;type:varchar(255)" json:"name"`
	Email            string     `gorm:"column:email;type:varchar(255);uniqueIndex" json:"email"`
	Password         string     `gorm:"column:password;type:varchar(255)" json:"password,omitempty"`
	EmailConfirmedAt *time.Time `gorm:"column:email_confirmed_at;type:timestamptz" json:"email_confirmed_at,omitempty"`
	Phone            string     `gorm:"column:phone;type:text;default:null" json:"phone,omitempty"`
	BannedUntil      *time.Time `gorm:"column:banned_until;type:timestamptz" json:"banned_until,omitempty"`
}

func (u *User) AfterFind(tx *gorm.DB) (err error) {
	if u.CryptedCitizenID == "" {
		return nil
	}

	u.CitizenID, err = shared.Decrypt(u.CryptedCitizenID)
	return err
}

func (u *User) DecryptFields() error {
	var err error
	u.CitizenID, err = shared.Decrypt(u.CryptedCitizenID)
	crypted, _ := shared.Decrypt(u.CryptedCitizenID)
	log.Println(u.CitizenID, err, u.CryptedCitizenID, crypted)
	return err
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.ID, err = uuid.NewV7()
	if err != nil {
		log.Println(err)
		return err
	}
	u.HashedCitizenID = shared.HashDeterministic(u.CitizenID)
	u.CryptedCitizenID, err = shared.Encrypt(u.CitizenID)

	return err
}
