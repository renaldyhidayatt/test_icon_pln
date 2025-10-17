package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Consumption struct {
	Name string `json:"name"`
}

type Booking struct {
	ID              string        `json:"id"`
	BookingDate     string        `json:"bookingDate"`
	OfficeName      string        `json:"officeName"`
	StartTime       string        `json:"startTime"`
	EndTime         string        `json:"endTime"`
	ListConsumption []Consumption `json:"listConsumption"`
	Participants    int           `json:"participants"`
	RoomName        string        `json:"roomName"`
}

type MasterKonsumsi struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	MaxPrice float64 `json:"maxPrice"`
}

type RoomSummary struct {
	RoomName            string             `json:"roomName"`
	NominalKonsumsi     float64            `json:"nominalKonsumsi"`
	PersentasePemakaian float64            `json:"persentasePemakaian"`
	KonsumsiDetail      map[string]float64 `json:"konsumsiDetail"`
	TotalPeserta        int                `json:"totalPeserta"`
	JumlahPemakaian     int                `json:"jumlahPemakaian"`
}

type UnitSummary struct {
	UnitName string        `json:"unitName"`
	Rooms    []RoomSummary `json:"rooms"`
}

type DashboardSummaryResponse struct {
	TotalUnit      int           `json:"totalUnit"`
	Data           []UnitSummary `json:"data"`
	PeriodeAwal    string        `json:"periodeAwal"`
	PeriodeAkhir   string        `json:"periodeAkhir"`
	TotalHariKerja int           `json:"totalHariKerja"`
}

func fetchBookings() ([]Booking, error) {
	url := "https://66876cc30bc7155dc017a662.mockapi.io/api/dummy-data/bookingList"
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var bookings []Booking
	if err := json.NewDecoder(resp.Body).Decode(&bookings); err != nil {
		return nil, err
	}
	return bookings, nil
}

func fetchMasterKonsumsi() (map[string]float64, error) {
	url := "https://6686cb5583c983911b03a7f3.mockapi.io/api/dummy-data/masterJenisKonsumsi"
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var konsumsiList []MasterKonsumsi
	if err := json.NewDecoder(resp.Body).Decode(&konsumsiList); err != nil {
		return nil, err
	}

	result := make(map[string]float64)
	for _, k := range konsumsiList {
		result[k.Name] = k.MaxPrice
	}
	return result, nil
}

func countWorkingDays(start, end time.Time) int {
	count := 0
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		weekday := d.Weekday()
		if weekday != time.Saturday && weekday != time.Sunday {
			count++
		}
	}
	return count
}

func getDateRange(bookings []Booking) (time.Time, time.Time, error) {
	if len(bookings) == 0 {
		return time.Time{}, time.Time{}, fmt.Errorf("tidak ada data booking")
	}

	firstDate, err := time.Parse(time.RFC3339, bookings[0].StartTime)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	minDate := firstDate
	maxDate := firstDate

	for _, b := range bookings {
		startTime, err := time.Parse(time.RFC3339, b.StartTime)
		if err != nil {
			continue
		}
		if startTime.Before(minDate) {
			minDate = startTime
		}
		if startTime.After(maxDate) {
			maxDate = startTime
		}
	}

	return minDate, maxDate, nil
}

func dashboardSummaryHandler(w http.ResponseWriter, r *http.Request) {
	bookings, err := fetchBookings()
	if err != nil {
		http.Error(w, fmt.Sprintf("Gagal ambil data booking: %v", err), http.StatusInternalServerError)
		return
	}

	if len(bookings) == 0 {
		http.Error(w, "Tidak ada data booking", http.StatusNotFound)
		return
	}

	konsumsiPrices, err := fetchMasterKonsumsi()
	if err != nil {
		http.Error(w, fmt.Sprintf("Gagal ambil data master konsumsi: %v", err), http.StatusInternalServerError)
		return
	}

	minDate, maxDate, err := getDateRange(bookings)
	if err != nil {
		http.Error(w, fmt.Sprintf("Gagal menghitung periode: %v", err), http.StatusInternalServerError)
		return
	}

	totalWorkingDays := countWorkingDays(minDate, maxDate)

	unitMap := make(map[string]map[string]*RoomSummary)

	for _, b := range bookings {
		if _, exists := unitMap[b.OfficeName]; !exists {
			unitMap[b.OfficeName] = make(map[string]*RoomSummary)
		}
		room := unitMap[b.OfficeName][b.RoomName]
		if room == nil {
			room = &RoomSummary{
				RoomName:        b.RoomName,
				KonsumsiDetail:  make(map[string]float64),
				TotalPeserta:    0,
				NominalKonsumsi: 0,
				JumlahPemakaian: 0,
			}
			unitMap[b.OfficeName][b.RoomName] = room
		}

		room.TotalPeserta += b.Participants
		room.JumlahPemakaian++

		for _, konsumsi := range b.ListConsumption {
			price := konsumsiPrices[konsumsi.Name]
			total := price * float64(b.Participants)
			room.KonsumsiDetail[konsumsi.Name] += total
			room.NominalKonsumsi += total
		}
	}

	var units []UnitSummary
	for unitName, rooms := range unitMap {
		var roomSummaries []RoomSummary
		for _, r := range rooms {
			if totalWorkingDays > 0 {
				r.PersentasePemakaian = (float64(r.JumlahPemakaian) / float64(totalWorkingDays)) * 100
				r.PersentasePemakaian = float64(int(r.PersentasePemakaian*100)) / 100
			}
			roomSummaries = append(roomSummaries, *r)
		}
		units = append(units, UnitSummary{
			UnitName: unitName,
			Rooms:    roomSummaries,
		})
	}

	response := DashboardSummaryResponse{
		TotalUnit:      len(units),
		Data:           units,
		PeriodeAwal:    minDate.Format("2006-01-02"),
		PeriodeAkhir:   maxDate.Format("2006-01-02"),
		TotalHariKerja: totalWorkingDays,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/api/dashboard-summary", dashboardSummaryHandler)

	fmt.Println("Server running at http://localhost:8080/api/dashboard-summary")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

