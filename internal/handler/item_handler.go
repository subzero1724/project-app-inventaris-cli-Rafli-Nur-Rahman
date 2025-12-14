package handler

import (
	"fmt"
	"strconv"
	"time"

	"Inventaris/config"
	"Inventaris/internal/models"
	repository "Inventaris/internal/repo"
	"Inventaris/internal/service"
	"Inventaris/internal/utils"

	"github.com/spf13/cobra"
)

func ItemCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "item",
		Short: "Manajemen barang inventaris",
	}

	cmd.AddCommand(
		addItemCmd(),
		listItemCmd(),
		detailItemCmd(),
		updateItemCmd(),
		deleteItemCmd(),
		searchItemCmd(),
		replaceItemCmd(),
		reportItemCmd(),
	)

	return cmd
}

func addItemCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "add",
		Short: "Tambah barang",
		Run: func(cmd *cobra.Command, args []string) {
			db, _ := config.ConnectDB()
			svc := service.NewItemService(
				repository.NewItemRepository(db),
			)

			name, _ := cmd.Flags().GetString("name")
			price, _ := cmd.Flags().GetFloat64("price")
			catID, _ := cmd.Flags().GetInt("category")

			err := svc.Create(models.Item{
				Name:         name,
				Price:        price,
				PurchaseDate: time.Now(),
				CategoryID:   catID,
			})

			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			fmt.Println("Barang berhasil ditambahkan")
		},
	}

	c.Flags().String("name", "", "Nama barang")
	c.Flags().Float64("price", 0, "Harga barang")
	c.Flags().Int("category", 0, "ID kategori")
	c.MarkFlagRequired("name")

	return c
}

func listItemCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Lihat semua barang",
		Run: func(cmd *cobra.Command, args []string) {
			db, _ := config.ConnectDB()
			svc := service.NewItemService(
				repository.NewItemRepository(db),
			)

			data, _ := svc.GetAll()
			utils.PrintItems(data)
		},
	}
}

func detailItemCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "detail [id]",
		Short: "Detail barang",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id, _ := strconv.Atoi(args[0])

			db, _ := config.ConnectDB()
			svc := service.NewItemService(
				repository.NewItemRepository(db),
			)

			data, err := svc.GetByID(id)
			if err != nil {
				fmt.Println("Barang tidak ditemukan")
				return
			}

			utils.PrintItems([]models.Item{data})
		},
	}
}

func updateItemCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "update [id]",
		Short: "Update barang",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id, _ := strconv.Atoi(args[0])
			name, _ := cmd.Flags().GetString("name")
			price, _ := cmd.Flags().GetFloat64("price")
			catID, _ := cmd.Flags().GetInt("category")

			db, _ := config.ConnectDB()
			svc := service.NewItemService(
				repository.NewItemRepository(db),
			)

			err := svc.Update(models.Item{
				ID:         id,
				Name:       name,
				Price:      price,
				CategoryID: catID,
			})

			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			fmt.Println("Barang berhasil diupdate")
		},
	}

	c.Flags().String("name", "", "Nama barang")
	c.Flags().Float64("price", 0, "Harga barang")
	c.Flags().Int("category", 0, "ID kategori")
	c.MarkFlagRequired("name")

	return c
}

func deleteItemCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete [id]",
		Short: "Hapus barang",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id, _ := strconv.Atoi(args[0])

			db, _ := config.ConnectDB()
			svc := service.NewItemService(
				repository.NewItemRepository(db),
			)

			svc.Delete(id)
			fmt.Println("Barang dihapus")
		},
	}
}

func searchItemCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search [keyword]",
		Short: "Cari barang berdasarkan nama",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			db, _ := config.ConnectDB()
			svc := service.NewItemService(
				repository.NewItemRepository(db),
			)

			data, _ := svc.Search(args[0])
			utils.PrintItems(data)
		},
	}
}

func replaceItemCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "replace",
		Short: "Barang yang perlu diganti (>100 hari)",
		Run: func(cmd *cobra.Command, args []string) {
			db, _ := config.ConnectDB()
			repo := repository.NewItemRepository(db)

			data, _ := repo.NeedReplacement()
			utils.PrintItems(data)
		},
	}
}

func reportItemCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "report [id]",
		Short: "Laporan depresiasi barang",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id, _ := strconv.Atoi(args[0])

			db, _ := config.ConnectDB()
			svc := service.NewItemService(
				repository.NewItemRepository(db),
			)

			item, _ := svc.GetByID(id)
			years := service.YearsUsed(item.PurchaseDate)
			value := service.Depreciation(item.Price, years)

			fmt.Printf(
				"Nilai awal: %.2f\nNilai setelah depresiasi (%d th): %.2f\n",
				item.Price, years, value,
			)
		},
	}
}
