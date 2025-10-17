## Practical Test

<img src="./images/practical.png" alt="practical" />

### Penjelasan

Program ini bikin **API (jalur data)** yang dipakai untuk menampilkan **ringkasan pemakaian ruangan** di dashboard — semacam laporan singkat yang nunjukin:

* Ruangan mana aja yang dipakai,
* Seberapa sering dipakai,
* Berapa orang yang pakai,
* Berapa total biaya konsumsi (makanan/snack),
* dan selama berapa hari kerja dalam periode tertentu.

---

### 🔹 Dari mana datanya?

API ini ngambil data dari dua sumber:

1. **Data pemesanan ruangan** – daftar siapa yang pesan, ruangan mana, tanggal berapa, dan berapa peserta.
2. **Data jenis konsumsi** – daftar harga untuk tiap jenis makanan atau snack (contohnya “Snack Siang” Rp20.000 per orang).

---

### 🔹 Apa yang dilakukan programnya?

#### 1. Ambil Data

Program akan mengambil (fetch) data dari dua API:

* Daftar booking ruangan
* Daftar harga konsumsi

Setelah itu, semua data dimasukkan ke dalam struktur di Go.

---

#### 2. Hitung Periode & Hari Kerja

Program cari tahu:

* Tanggal booking paling awal dan paling akhir
* Berapa **jumlah hari kerja (Senin–Jumat)** di antara tanggal itu

Contohnya:

> Dari 1 Januari 2024 sampai 31 Januari 2024
> = ada 23 hari kerja (tanpa Sabtu-Minggu)

---

#### 3. Kelompokkan Data per Unit dan Ruangan

Program ngelompokkin semua data berdasarkan:

* **Unit kantor** (misal: UID JAYA, UID SURABAYA)
* **Nama ruangan** (misal: Ruang Borobudur, Ruang Malioboro)

Jadi, tiap unit punya daftar ruangan, dan tiap ruangan punya detailnya sendiri.

---

#### 4. Hitung Total dan Persentase

Untuk setiap ruangan, program menghitung:

* Total berapa kali ruangan dipakai
* Berapa total peserta
* Total biaya konsumsi (jumlah peserta × harga konsumsi)
* Persentase pemakaian ruangan

**Rumus persentase:**

```
(pemakaian ruangan / total hari kerja) × 100
```

Jadi kalau:

* Ruang Borobudur dipakai 6 kali dari 26 hari kerja,
  maka:

> Persentase = (6 / 26) × 100 = **23.08%**

Artinya ruangan itu dipakai sekitar seperempat dari hari kerja bulan itu.

---

#### 5. Kirim Hasil ke Frontend (Dashboard)

Setelah dihitung semua, API akan mengembalikan hasil dalam bentuk JSON (data yang bisa dibaca oleh aplikasi web).

Contohnya:

```json
{
    "totalUnit": 9,
    "data": [
        {
            "unitName": "UID JABAR",
            "rooms": [
                {
                    "roomName": "Ruang Rinjani",
                    "nominalKonsumsi": 1350000,
                    "persentasePemakaian": 0.36,
                    "konsumsiDetail": {
                        "Makan Siang": 810000,
                        "Snack Sore": 540000
                    },
                    "totalPeserta": 27,
                    "jumlahPemakaian": 1
                },
                {
                    "roomName": "Ruang Galunggung",
                    "nominalKonsumsi": 1610000,
                    "persentasePemakaian": 0.36,
                    "konsumsiDetail": {
                        "Makan Siang": 690000,
                        "Snack Siang": 460000,
                        "Snack Sore": 460000
                    },
                    "totalPeserta": 23,
                    "jumlahPemakaian": 1
                },
                {
                    "roomName": "Ruang Semeru",
                    "nominalKonsumsi": 1760000,
                    "persentasePemakaian": 1.09,
                    "konsumsiDetail": {
                        "Makan Siang": 600000,
                        "Snack Siang": 400000,
                        "Snack Sore": 760000
                    },
                    "totalPeserta": 58,
                    "jumlahPemakaian": 3
                },
                {
                    "roomName": "Ruang Bromo",
                    "nominalKonsumsi": 1400000,
                    "persentasePemakaian": 0.36,
                    "konsumsiDetail": {
                        "Makan Siang": 600000,
                        "Snack Siang": 400000,
                        "Snack Sore": 400000
                    },
                    "totalPeserta": 20,
                    "jumlahPemakaian": 1
                }
            ]
        }
    ],
    "periodeAwal": "2024-01-03",
    "periodeAkhir": "2025-01-19",
    "totalHariKerja": 273
}
```

---

### 🔹 Penjelasan hasilnya:

* **`totalUnit`** → ada berapa unit kantor
* **`periodeAwal` & `periodeAkhir`** → tanggal awal dan akhir analisis
* **`totalHariKerja`** → jumlah hari kerja dalam periode itu
* **`nominalKonsumsi`** → total biaya makanan/snack untuk ruangan
* **`persentasePemakaian`** → seberapa sering ruangan dipakai
* **`konsumsiDetail`** → rincian biaya per jenis konsumsi
* **`totalPeserta`** → jumlah orang yang ikut rapat di ruangan itu
* **`jumlahPemakaian`** → berapa kali ruangan dipakai
