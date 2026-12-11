package models

import (
	"context"
	"errors"
	"github.com/AdityaKK0407/loquihub/helpers"
	"github.com/AdityaKK0407/loquihub/initializers"
	"github.com/AdityaKK0407/loquihub/views"
	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func DBLogin(username string, password string) (bool, error) {
	sql := `select client_password from clients where client_username=$1`
	row := initializers.Pool.QueryRow(context.Background(), sql, username)

	var hashedPassword string
	if err := row.Scan(&hashedPassword); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	match, err := argon2id.ComparePasswordAndHash(password, hashedPassword)
	if err != nil {
		return false, err
	}
	return match, nil
}

func UsernameExists(username string) (bool, error) {
	sql := `
		select count(client_username) from clients
		where client_username=$1
	`
	row := initializers.Pool.QueryRow(context.Background(), sql, username)

	var count int8

	if err := row.Scan(&count); err != nil {
		return false, err
	}
	return count == 1, nil
}

func GetEmail(username string) (string, error) {
	sql := `
		select client_email from clients where client_username=$1
	`

	row := initializers.Pool.QueryRow(context.Background(), sql, username)
	var byteEmail []byte

	if err := row.Scan(&byteEmail); err != nil {
		return "", err
	}
	return helpers.Decrypt(byteEmail)
}

func DBRegister(username string, password string, email string) (bool, error) {
	hashedPassword, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return false, err
	}

	hashedEmail, err := helpers.Encrypt([]byte(email))
	if err != nil {
		return false, err
	}

	sql := `
		insert into clients
		(client_username, client_password, client_email)
		values ($1, $2, $3)
	`

	_, err = initializers.Pool.Exec(context.Background(), sql, username, hashedPassword, hashedEmail)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {
				return false, nil
			}
		}
		return false, err
	}
	return true, nil
}

func GetDBRooms(username string) ([]views.RoomList, error) {
	sql := `
		select r.room_name, a.client_username as admin_username
		from clients c
		join clients_in_room cir
		on c.client_id=cir.client_id
		join rooms r
		on cir.room_id=r.room_id
		join clients a
		on r.admin_client=a.client_id
		where c.client_username=$1
	`

	rows, err := initializers.Pool.Query(context.Background(), sql, username)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	rooms := make([]views.RoomList, 0)

	for rows.Next() {
		var room views.RoomList
		if err := rows.Scan(&room.Name, &room.Admin); err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return rooms, nil
}

func ValidateRoomExists(name string) (bool, error) {
	sql := `select count(room_name) from rooms where room_name=$1`
	row := initializers.Pool.QueryRow(context.Background(), sql, name)

	var count uint8

	if err := row.Scan(&count); err != nil {
		return false, err
	}
	return count == 1, nil
}

func CreateNewRoom(name string, password string, admin string) (bool, error) {
	hashedPassword, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return false, err
	}

	tx, err := initializers.Pool.Begin(context.Background())
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.Background())

	sql := `
		insert into rooms (room_name, room_password, admin_client)
		select $1, $2, client_id
		from clients
		where client_username=$3
	`

	_, err = tx.Exec(context.Background(), sql, name, hashedPassword, admin)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {
				return false, nil
			}
		}
		return false, err
	}

	sql = `
		insert into clients_in_room (room_id, client_id, role)
		select r.room_id, c.client_id, 'admin'
		from rooms r, clients c
		where room_name=$1 and client_username=$2
	`

	_, err = tx.Exec(context.Background(), sql, name, admin)
	if err != nil {
		return false, err
	}

	err = tx.Commit(context.Background())
	if err != nil {
		return false, err
	}
	return true, nil
}

func RoomAuth(room string, password string) (bool, error) {
	sql := `
		select room_password from rooms
		where room_name=$1
	`

	row := initializers.Pool.QueryRow(context.Background(), sql, room)

	var hashedPassword string

	if err := row.Scan(&hashedPassword); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	match, err := argon2id.ComparePasswordAndHash(password, hashedPassword)
	if err != nil {
		return false, err
	}
	return match, nil
}

func UserInRoom(room string, user string) (bool, error) {
	sql := `
		select exists (
			select 1 from clients_in_room cir
			join rooms r on cir.room_id=r.room_id
			join clients c on cir.client_id=c.client_id
			where r.room_name=$1 and c.client_username=$2
		)
	`
	row := initializers.Pool.QueryRow(context.Background(), sql, room, user)

	var member bool
	if err := row.Scan(&member); err != nil {
		return false, err
	}

	return member, nil
}

func AddUserToRoom(room string, user string, role string) error {
	sql := `
		insert into clients_in_room (room_id, client_id, role)
		select r.room_id, c.client_id, $3
		from rooms r, clients c
		where room_name=$1 and client_username=$2
		on conflict do nothing
	`

	_, err := initializers.Pool.Exec(context.Background(), sql, room, user, role)
	if err != nil {
		return err
	}
	return nil
}

func ReadMessages(room string, client string) ([]views.Message, error) {
	sql := `
		select data, c.client_username, r.room_name, m.created_at, (c.client_username=$2) from
		messages m join rooms r on m.receiver_room=r.room_id
		join clients c on m.sender=c.client_id
		where r.room_name=$1
		order by m.created_at
	`

	rows, err := initializers.Pool.Query(context.Background(), sql, room, client)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	messages := make([]views.Message, 0)

	for rows.Next() {
		message := views.Message{}
		if err := rows.Scan(&message.Text, &message.Sender, &message.Room, &message.Time, &message.IsSelf); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return messages, nil
}

func StoreMessage(message views.Message) error {
	sql := `
		insert into messages (data, sender, receiver_room, created_at)
		select $1, c.client_id, r.room_id, $4
		from clients c, rooms r
		where c.client_username=$2 and r.room_name=$3
	`

	_, err := initializers.Pool.Exec(context.Background(), sql, message.Text, message.Sender, message.Room, message.Time)
	if err != nil {
		return err
	}
	return nil
}
