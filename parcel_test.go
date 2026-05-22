package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	addedParcel, err := store.Add(parcel)
	require.NoError(t, err, "Ошибка добавления строки")
	require.NotEqual(t, addedParcel, 0, "Идентификатор добавленой строки не должен быть равен нулю")

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	retrievedParcel, err := store.Get(addedParcel)
	require.NoError(t, err, "Ошибка в получении данных о посылке")

	require.Equal(t, retrievedParcel.Client, parcel.Client, "Клиенты должны быть равны")
	require.Equal(t, retrievedParcel.Status, parcel.Status, "Статусы должны быть равны")
	require.Equal(t, retrievedParcel.Address, parcel.Address, "Адреса должны быть равны")
	require.Equal(t, retrievedParcel.CreatedAt, parcel.CreatedAt, "Даты должны быть равны")

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
	err = store.Delete(addedParcel)
	require.NoError(t, err, "Ошибка при удалении посылки")

	retrievedAfterDelete, err := store.Get(addedParcel)
	require.Error(t, err, "Ошибка при удалении посылки")
	require.Equal(t, 0, retrievedAfterDelete.Number)
	require.Equal(t, 0, retrievedAfterDelete.Client)
	require.Equal(t, "", retrievedAfterDelete.Status)
	require.Equal(t, "", retrievedAfterDelete.Address)
	require.Equal(t, "", retrievedAfterDelete.CreatedAt)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	addedParcel, err := store.Add(parcel)
	require.NoError(t, err, "Ошибка добавления строки")
	require.NotEqual(t, addedParcel, 0, "Идентификатор добавленой строки не должен быть равен нулю")

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"

	err = store.SetAddress(addedParcel, newAddress)
	require.NoError(t, err, "Ошибка изменения адреса")

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	retrievedParcel, err := store.Get(addedParcel)
	require.NoError(t, err, "Ошибка в получении данных о посылке")

	require.Equal(t, retrievedParcel.Address, newAddress, "Адреса должны быть равны")
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	addedParcel, err := store.Add(parcel)
	require.NoError(t, err, "Ошибка добавления строки")
	require.NotEqual(t, addedParcel, 0, "Идентификатор добавленой строки не должен быть равен нулю")

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	newStatus := ParcelStatusDelivered

	err = store.SetStatus(addedParcel, newStatus)
	require.NoError(t, err, "Ошибка изменения статуса")

	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	retrievedParcel, err := store.Get(addedParcel)
	require.NoError(t, err, "Ошибка в получении данных о посылке")

	require.Equal(t, retrievedParcel.Status, newStatus, "Статусы должны быть равны")
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i]) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		require.NoError(t, err, "Ошибка при добавлении посылки %d", i)
		require.NotEqual(t, id, 0, "Идентификатор добавленой строки не должен быть равен нулю")

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)                                                                            // получите список посылок по идентификатору клиента, сохранённого в переменной client
	require.NoError(t, err, "Ошибка при получении списка посылок")                                                             // убедитесь в отсутствии ошибки
	require.Equal(t, len(storedParcels), len(parcels), "Количество полученных посылок не совпадает с количеством добавленных") // убедитесь, что количество полученных посылок совпадает с количеством добавленных

	// check
	for _, parcel := range storedParcels {
		expectedParcel, exists := parcelMap[parcel.Number]                       // в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		require.True(t, exists, "Посылку с №%d не удалось найти", parcel.Number) // убедитесь, что все посылки из storedParcels есть в parcelMap
		require.Equal(t, parcel.Client, expectedParcel.Client, "Клиенты с №%d должны совпадать", parcel.Number)
		require.Equal(t, parcel.Status, expectedParcel.Status, "Статусы с №%d должны совпадать", parcel.Number)
		require.Equal(t, parcel.Address, expectedParcel.Address, "Адреса с №%d должны совпадать", parcel.Number)
		require.Equal(t, parcel.CreatedAt, expectedParcel.CreatedAt, "Даты с №%d должны совпадать", parcel.Number) // убедитесь, что значения полей полученных посылок заполнены верно
	}
}
