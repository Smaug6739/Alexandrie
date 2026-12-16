package repositories

import (
	"alexandrie/models"
	"alexandrie/types"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type UserRepositoryImpl struct {
	db *sqlx.DB
}

type UserRepository interface {
	GetAll() ([]*models.User, error)
	GetByID(id types.Snowflake, secrets bool) (*models.User, error)
	GetByUsername(username string) (*models.User, error)
	GetAppAdmins() ([]*models.User, error)
	HasPassword(id types.Snowflake) (bool, error)
	SearchPublic(query string) ([]*models.User, error)
	CheckUsernameExists(username string) (bool, error)
	Create(user *models.User) (*models.User, error)
	Update(id types.Snowflake, user *models.User) (*models.User, error)
	UpdateProfile(id types.Snowflake, user *models.User) error
	UpdatePassword(id types.Snowflake, password string) error
	UpdatePasswordResetToken(id types.Snowflake, resetToken string) error
	UpdateTOTP(id types.Snowflake, secret string, enabled bool) error
	UpdateRole(id types.Snowflake, role int) error // Separate method for security
	Delete(id types.Snowflake) error
}

func NewUserRepository(db *sqlx.DB) UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (r *UserRepositoryImpl) GetAll() ([]*models.User, error) {
	var users []*models.User
	err := r.db.Select(&users, `
		SELECT id, type, username, firstname, lastname, role, avatar, email, totp_enabled, totp_forced, created_timestamp, updated_timestamp 
		FROM users 
		ORDER BY created_timestamp DESC`)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	return users, nil
}

func (r *UserRepositoryImpl) GetByID(id types.Snowflake, secrets bool) (*models.User, error) {
	var user models.User
	var err error
	if secrets {
		err = r.db.Get(&user, `
			SELECT id, username, firstname, lastname, role, avatar, email, password, totp_secret, totp_enabled, totp_forced, created_timestamp, updated_timestamp 
			FROM users 
			WHERE id = ?`, id)
	} else {
		err = r.db.Get(&user, `
		SELECT id, username, firstname, lastname, role, avatar, email, totp_enabled, totp_forced, created_timestamp, updated_timestamp 
		FROM users 
		WHERE id = ?`, id)
	}
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return &user, nil
}

func (r *UserRepositoryImpl) GetByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.db.Get(&user, `
		SELECT id, username, firstname, lastname, role, avatar, email, password, totp_enabled, created_timestamp, updated_timestamp, totp_forced 
		FROM users 
		WHERE username = ?`, username)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}
	return &user, nil
}

func (r *UserRepositoryImpl) GetAppAdmins() ([]*models.User, error) {
	var admins []*models.User
	err := r.db.Select(&admins, `SELECT id, username, role, created_timestamp, updated_timestamp FROM users WHERE role = 2`)
	if err != nil {
		return nil, fmt.Errorf("failed to get app admins: %w", err)
	}
	return admins, nil
}

func (r *UserRepositoryImpl) HasPassword(id types.Snowflake) (bool, error) {
	var count int
	err := r.db.Get(&count, `SELECT COUNT(*) FROM users WHERE id = ? AND password IS NOT NULL`, id)
	if err != nil {
		return false, fmt.Errorf("failed to check if user has password: %w", err)
	}
	return count > 0, nil
}

func (r *UserRepositoryImpl) SearchPublic(query string) ([]*models.User, error) {
	var users []*models.User

	if len(query) < 3 {
		return users, nil
	}

	err := r.db.Select(&users, `
		SELECT
			id,
			username,
			avatar,
			created_timestamp,
			updated_timestamp
		FROM users
		WHERE
			username LIKE ?
			OR email = ?
			OR id = ?
		ORDER BY
			CASE
				WHEN username = ? THEN 0
				WHEN username LIKE ? THEN 1
				ELSE 2
			END,
			username ASC
		LIMIT 10`,
		"%"+query+"%",
		query,
		query,
		query,
		query+"%",
	)

	if err != nil {
		return nil, fmt.Errorf("failed to search public users: %w", err)
	}

	return users, nil
}
func (r *UserRepositoryImpl) CheckUsernameExists(username string) (bool, error) {
	var count int
	err := r.db.Get(&count, `SELECT COUNT(*) FROM users WHERE username = ?`, username)
	if err != nil {
		return false, fmt.Errorf("failed to check username exists: %w", err)
	}
	return count > 0, nil
}

func (r *UserRepositoryImpl) Create(user *models.User) (*models.User, error) {
	_, err := r.db.NamedExec(`
		INSERT INTO users (id, username, firstname, lastname, role, type, avatar, email, password, created_timestamp, updated_timestamp, totp_forced) 
		VALUES (:id, :username, :firstname, :lastname, :role, :type, :avatar, :email, :password, :created_timestamp, :updated_timestamp, :totp_forced)`,
		user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return user, nil
}

func (r *UserRepositoryImpl) Update(id types.Snowflake, user *models.User) (*models.User, error) {
	_, err := r.db.Exec(`
		UPDATE users 
		SET username=?, firstname=?, lastname=?, type=?, avatar=?, email=?, updated_timestamp=?, totp_forced=?
		WHERE id=?`,
		user.Username, user.Firstname, user.Lastname, user.Type, user.Avatar, user.Email, user.UpdatedTimestamp, user.TOTPForced, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}
	return user, nil
}

// UpdateProfile only writes the profile columns, so credentials, role and account type
// are never touched by an automated profile refresh.
func (r *UserRepositoryImpl) UpdateProfile(id types.Snowflake, user *models.User) error {
	_, err := r.db.Exec(`
		UPDATE users 
		SET firstname=?, lastname=?, avatar=?, email=?, updated_timestamp=?
		WHERE id=?`,
		user.Firstname, user.Lastname, user.Avatar, user.Email, user.UpdatedTimestamp, id)
	if err != nil {
		return fmt.Errorf("failed to update user profile: %w", err)
	}
	return nil
}

func (r *UserRepositoryImpl) UpdatePassword(id types.Snowflake, password string) error {
	_, err := r.db.Exec(`UPDATE users SET password=?, password_reset_token=NULL WHERE id=?`, password, id)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	return nil
}

func (r *UserRepositoryImpl) UpdatePasswordResetToken(id types.Snowflake, resetToken string) error {
	_, err := r.db.Exec(`UPDATE users SET password_reset_token=? WHERE id=?`, resetToken, id)
	if err != nil {
		return fmt.Errorf("failed to update password reset token: %w", err)
	}
	return nil
}

func (r *UserRepositoryImpl) UpdateTOTP(id types.Snowflake, secret string, enabled bool) error {
	_, err := r.db.Exec(`UPDATE users SET totp_secret=?, totp_enabled=? WHERE id=?`, secret, enabled, id)
	if err != nil {
		return fmt.Errorf("failed to update TOTP settings: %w", err)
	}
	return nil
}

func (r *UserRepositoryImpl) UpdateRole(id types.Snowflake, role int) error {
	_, err := r.db.Exec(`UPDATE users SET role=? WHERE id=?`, role, id)
	if err != nil {
		return fmt.Errorf("failed to update user role: %w", err)
	}
	return nil
}

func (r *UserRepositoryImpl) Delete(id types.Snowflake) error {
	_, err := r.db.Exec(`DELETE FROM users WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}
