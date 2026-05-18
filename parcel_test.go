package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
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
	// настройте подключение к БД

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)

	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	service := NewParcelService(store)

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора

	testAdd, err := service.Register(parcel.Client, parcel.Address)

	require.NoError(t, err)
	require.NotZero(t, testAdd.Number)

	assert.Equal(t, parcel.Client, testAdd.Client)
	assert.Equal(t, parcel.Address, testAdd.Address)
	assert.Equal(t, ParcelStatusRegistered, testAdd.Status)

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel

	testGet, err := store.Get(testAdd.Number)
	require.NoError(t, err)

	assert.Equal(t, testAdd.Number, testGet.Number)
	assert.Equal(t, parcel.Client, testGet.Client)
	assert.Equal(t, parcel.Address, testGet.Address)
	assert.Equal(t, ParcelStatusRegistered, testGet.Status)

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД

	err = store.Delete(testAdd.Number)
	require.NoError(t, err)

	_, err = store.Get(testAdd.Number)
	assert.Error(t, err)

}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	// настройте подключение к БД

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)

	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	service := NewParcelService(store)

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора

	testAdd, err := service.Register(parcel.Client, parcel.Address)

	require.NoError(t, err)
	require.NotZero(t, testAdd.Number)

	assert.Equal(t, parcel.Client, testAdd.Client)
	assert.Equal(t, parcel.Address, testAdd.Address)
	assert.Equal(t, ParcelStatusRegistered, testAdd.Status)

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"

	err = service.ChangeAddress(testAdd.Number, newAddress)
	require.NoError(t, err)

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился

	res, err := store.Get(testAdd.Number)
	require.NoError(t, err)

	assert.Equal(t, newAddress, res.Address)

}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	// настройте подключение к БД

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)

	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	service := NewParcelService(store)

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	testAdd, err := service.Register(parcel.Client, parcel.Address)

	require.NoError(t, err)
	require.NotZero(t, testAdd.Number)

	// set status
	// обновите статус, убедитесь в отсутствии ошибки

	err = service.NextStatus(testAdd.Number)
	require.NoError(t, err)

	// check
	// получите добавленную посылку и убедитесь, что статус обновился

	res, err := service.store.Get(testAdd.Number)
	require.NoError(t, err)

	assert.Equal(t, ParcelStatusSent, res.Status)

}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	// настройте подключение к БД

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)

	defer db.Close()

	store := NewParcelStore(db)
	//parcel := getTestParcel()
	service := NewParcelService(store)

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
		// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		registered, err := service.Register(parcels[i].Client, parcels[i].Address)
		require.NoError(t, err)
		require.NotZero(t, registered.Number)

		id := registered.Number
		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	//storedParcels, err := // получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных

	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	assert.Len(t, storedParcels, len(parcels))

	// check
	for _, parcel := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно

		val, ok := parcelMap[parcel.Number]
		require.True(t, ok, "посылка %d должна быть в parcelMap", parcel.Number)
		assert.Equal(t, val.Client, parcel.Client)
		assert.Equal(t, val.Address, parcel.Address)
		assert.Equal(t, val.Status, parcel.Status)

	}
}
