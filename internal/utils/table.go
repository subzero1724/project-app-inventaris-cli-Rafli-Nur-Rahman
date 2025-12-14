package utils

import (
	"Inventaris/internal/models"
	"fmt"
	"os"
	"text/tabwriter"
)

func PrintCategories(data []models.Category) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ID\tNama\tDeskripsi")
	for _, d := range data {
		fmt.Fprintf(w, "%d\t%s\t%s\n", d.ID, d.Name, d.Description)
	}
	w.Flush()
}

func PrintItems(data []models.Item) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ID\tNama\tHarga\tTanggal Beli\tKategori")
	for _, d := range data {
		fmt.Fprintf(w, "%d\t%s\t%.2f\t%s\t%d\n",
			d.ID, d.Name, d.Price, d.PurchaseDate.Format("2006-01-02"), d.CategoryID)
	}
	w.Flush()
}
