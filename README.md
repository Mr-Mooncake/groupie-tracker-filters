# Groupie Tracker

A web application built in Go that consumes an external RESTful API to present data visualisations for artists, concert locations, dates, and relations, featuring custom client-server interaction.

---

## 🚀 Features

* **Data Aggregation:** Consumes and processes API endpoints for artists, concert locations, dates, and relation mappings.
* **Visual Data Presentation:** Displays band and artist profiles cleanly through custom dynamic HTML/CSS components.
* **Client-Server Interaction:** Implements dynamic client-to-server communication triggered by user actions.
* **Zero External Dependencies:** Built entirely with Go's standard library.
* **Fault Tolerant:** Centralized HTTP error handling preventing server crashes on bad requests or missing routes.

---

## 🛠️ Built With

* **Backend:** [Go](https://go.dev/) (Standard Library only: `net/http`, `html/template`, `encoding/json`)
* **Frontend:** HTML5, CSS3, JavaScript (Vanilla)

---

📂 Project Structure

```text
groupie-tracker/
├── main.go               # Server initialization & route handlers
├── pkg/                  # Core application logic
│   ├── api/              # API fetching & JSON parsing logic
│   ├── models/           # Data structs for JSON endpoints
│   └── handlers/         # Request handlers & template rendering
├── web/                  # Web assets
│   ├── templates/        # HTML templates
│   └── static/           # CSS, images, and client JS
└── README.md