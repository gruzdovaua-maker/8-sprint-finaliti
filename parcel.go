package main

import (
	"database/sql"
)

// хранит указатель на sql.DB и предоставляет методы для работы с таблицей parcel
type ParcelStore struct {
	db *sql.DB
}

// NewParcelStore создаёт новый ParcelStore с переданным подключением
func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

// Add добавляет новую посылку в таблицу parcel и возвращает её идентификатор
func (s ParcelStore) Add(p Parcel) (int, error) {
	// выполняем INSERT с именованными параметрами
	res, err := s.db.Exec(
		"INSERT INTO parcel (client, status, address, created_at) VALUES (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt),
	)
	if err != nil {
		return 0, err
	}

	//получаем id только что добавленной строки
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

// Get возвращает посылку по её номеру
func (s ParcelStore) Get(number int) (Parcel, error) {
	p := Parcel{}

	row := s.db.QueryRow(
		"SELECT number, client, status, address, created_at FROM parcel WHERE number = :number",
		sql.Named("number", number),
	)

	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return p, err
	}

	return p, nil
}

// GetByClient возвращает все посылки клиента
// если у клиента нет посылок ернёт пустой срез без ошибки
func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	var res []Parcel

	// Query потому что строк может быть несколько
	rows, err := s.db.Query(
		"SELECT number, client, status, address, created_at FROM parcel WHERE client = :client",
		sql.Named("client", client),
	)
	if err != nil {
		return nil, err
	}
	//defer гарантирует,что закроется при выходе из функции
	defer rows.Close()

	for rows.Next() {
		p := Parcel{}

		err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, err
		}

		res = append(res, p)
	}

	//проверка не было ли ошибок во время итерации (важно после rows.Next())
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

// SetStatus обновляет статус посылки по номеру
func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec(
		"UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number),
	)
	return err
}

// SetAddress обновляет адрес доставки, по ТЗ менять адрес можно только у посылки в статусе registered
// поэтому в WHERE добавляем условие по статусу (аналогично с Delete)
func (s ParcelStore) SetAddress(number int, address string) error {
	_, err := s.db.Exec(
		"UPDATE parcel SET address = :address WHERE number = :number AND status = :status",
		sql.Named("address", address),
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered),
	)
	return err
}
func (s ParcelStore) Delete(number int) error {
	_, err := s.db.Exec(
		"DELETE FROM parcel WHERE number = :number AND status = :status",
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered),
	)
	return err
}
