package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

// ==========================================
// 1. STRUKTUR DATA (MODEL)
// ==========================================

type User struct {
	ID       int
	Username string
	Password string
	Role     string // "admin" atau "petugas"
}

type Transaksi struct {
	ID             int
	Nopol          string
	JenisKendaraan string // "mobil" atau "motor"
	IsMember       bool
	Durasi         int // dalam jam
	TotalBiaya     int
	Status         string // "Masuk" atau "Keluar"
}

// Data Simulator (In-Memory Database)
var Users = []User{
	{ID: 1, Username: "admin", Password: "123", Role: "admin"},
	{ID: 2, Username: "budi", Password: "123", Role: "petugas"},
}

var TransaksiList = []Transaksi{}
var userIDCounter = 3
var transaksiIDCounter = 1

const MaxKuota = 100

// Load semua template HTML dari folder templates
var tmpl *template.Template

func init() {
	// Membaca semua file .html di dalam folder templates
	tmpl = template.Must(template.ParseGlob("templates/*.html"))
}

// ==========================================
// 2. ALGORITMA YANG DIMINTA
// ==========================================

// [A] Sequential Search
func sequentialSearchUser(username string) (User, int) {
	for i, u := range Users {
		if u.Username == username {
			return u, i
		}
	}
	return User{}, -1
}

// [B] Selection Sort
func selectionSortByNopol(arr []Transaksi) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if arr[j].Nopol < arr[minIdx].Nopol {
				minIdx = j
			}
		}
		arr[i], arr[minIdx] = arr[minIdx], arr[i]
	}
}

// [C] Binary Search
func binarySearchByNopol(arr []Transaksi, target string) int {
	selectionSortByNopol(arr)
	low := 0
	high := len(arr) - 1

	for low <= high {
		mid := low + (high-low)/2
		if arr[mid].Nopol == target {
			return mid
		}
		if arr[mid].Nopol < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

// [D] Insertion Sort (Descending)
func insertionSortByBiayaDesc(arr []Transaksi) {
	n := len(arr)
	for i := 1; i < n; i++ {
		key := arr[i]
		j := i - 1
		for j >= 0 && arr[j].TotalBiaya < key.TotalBiaya {
			arr[j+1] = arr[j]
			j = j - 1
		}
		arr[j+1] = key
	}
}

// ==========================================
// 3. FUNGSI BISNIS LOGIK
// ==========================================

func countKuotaAktif(jenis string) int {
	count := 0
	for _, t := range TransaksiList {
		if t.JenisKendaraan == jenis && t.Status == "Masuk" {
			count++
		}
	}
	return count
}

func hitungBiayaParkir(jenis string, durasi int, isMember bool) int {
	tarif := 2000
	if jenis == "mobil" {
		tarif = 5000
	}
	total := tarif * durasi
	if isMember {
		total = int(float64(total) * 0.8)
	}
	if total > 100000 {
		total = 100000
	}
	return total
}

func hitungTotalPendapatan() int {
	total := 0
	for _, t := range TransaksiList {
		if t.Status == "Keluar" {
			total += t.TotalBiaya
		}
	}
	return total
}

// ==========================================
// 4. WEB CONTROLLER / HANDLERS
// ==========================================

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var errMsg string
	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		user, idx := sequentialSearchUser(username)
		if idx != -1 && user.Password == password {
			http.SetCookie(w, &http.Cookie{Name: "session_role", Value: user.Role})
			http.SetCookie(w, &http.Cookie{Name: "session_user", Value: user.Username})

			if user.Role == "admin" {
				http.Redirect(w, r, "/admin", http.StatusSeeOther)
				return
			} else {
				http.Redirect(w, r, "/petugas", http.StatusSeeOther)
				return
			}
		}
		errMsg = "Username atau Password salah!"
	}
	tmpl.ExecuteTemplate(w, "login.html", errMsg)
}

func AdminHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_role")
	if err != nil || cookie.Value != "admin" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	action := r.URL.Query().Get("action")
	if r.Method == http.MethodPost {
		if action == "add" {
			username := r.FormValue("username")
			password := r.FormValue("password")
			if username != "" && password != "" {
				Users = append(Users, User{ID: userIDCounter, Username: username, Password: password, Role: "petugas"})
				userIDCounter++
			}
		} else if action == "edit" {
			id, _ := strconv.Atoi(r.FormValue("id"))
			username := r.FormValue("username")
			password := r.FormValue("password")
			for i, u := range Users {
				if u.ID == id && u.Role == "petugas" {
					Users[i].Username = username
					Users[i].Password = password
					break
				}
			}
		}
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	//
	if action == "delete" {
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		for i, u := range Users {
			if u.ID == id && u.Role == "petugas" {
				Users = append(Users[:i], Users[i+1:]...)
				break
			}
		}
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	var listPetugas []User
	for _, u := range Users {
		if u.Role == "petugas" {
			listPetugas = append(listPetugas, u)
		}
	}
	tmpl.ExecuteTemplate(w, "admin.html", listPetugas)
}

func PetugasHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_role")
	if err != nil || cookie.Value != "petugas" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	searchKeyword := r.URL.Query().Get("search")
	sortAction := r.URL.Query().Get("sort")
	var msgError string

	action := r.URL.Query().Get("action")
	if r.Method == http.MethodPost {
		if action == "masuk" {
			nopol := strings.ToUpper(r.FormValue("nopol"))
			jenis := r.FormValue("jenis")
			isMember := r.FormValue("member") == "true"

			if countKuotaAktif(jenis) >= MaxKuota {
				msgError = fmt.Sprintf("Kuota Parkir %s Sudah Penuh (Maks %d)!", jenis, MaxKuota)
			} else if nopol != "" {
				TransaksiList = append(TransaksiList, Transaksi{
					ID:             transaksiIDCounter,
					Nopol:          nopol,
					JenisKendaraan: jenis,
					IsMember:       isMember,
					Status:         "Masuk",
				})
				transaksiIDCounter++
			}
		} else if action == "keluar" {
			id, _ := strconv.Atoi(r.FormValue("id"))
			durasi, _ := strconv.Atoi(r.FormValue("durasi"))

			for i, t := range TransaksiList {
				if t.ID == id {
					TransaksiList[i].Durasi = durasi
					TransaksiList[i].TotalBiaya = hitungBiayaParkir(t.JenisKendaraan, durasi, t.IsMember)
					TransaksiList[i].Status = "Keluar"
					break
				}
			}
		}
		if msgError == "" {
			http.Redirect(w, r, "/petugas", http.StatusSeeOther)
			return
		}
	}

	if action == "delete" {
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		for i, t := range TransaksiList {
			if t.ID == id {
				TransaksiList = append(TransaksiList[:i], TransaksiList[i+1:]...)
				break
			}
		}
		http.Redirect(w, r, "/petugas", http.StatusSeeOther)
		return
	}

	displayList := make([]Transaksi, len(TransaksiList))
	copy(displayList, TransaksiList)

	if sortAction == "biaya_desc" {
		insertionSortByBiayaDesc(displayList)
	}

	if searchKeyword != "" {
		searchKeyword = strings.ToUpper(searchKeyword)
		idx := binarySearchByNopol(displayList, searchKeyword)
		if idx != -1 {
			displayList = []Transaksi{displayList[idx]}
		} else {
			displayList = []Transaksi{}
		}
	}

	data := map[string]interface{}{
		"Transaksi":       displayList,
		"KuotaMobil":      countKuotaAktif("mobil"),
		"KuotaMotor":      countKuotaAktif("motor"),
		"TotalPendapatan": hitungTotalPendapatan(),
		"Error":           msgError,
		"SearchKeyword":   searchKeyword,
	}

	tmpl.ExecuteTemplate(w, "petugas.html", data)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "session_role", MaxAge: -1})
	http.SetCookie(w, &http.Cookie{Name: "session_user", MaxAge: -1})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	http.HandleFunc("/", LoginHandler)
	http.HandleFunc("/admin", AdminHandler)
	http.HandleFunc("/petugas", PetugasHandler)
	http.HandleFunc("/logout", LogoutHandler)

	fmt.Println("Server berjalan di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
