package handler

import (
	"fmt"
	"strconv"

	"Inventaris/config"
	"Inventaris/internal/models"
	repository "Inventaris/internal/repo"
	"Inventaris/internal/service"
	"Inventaris/internal/utils"

	"github.com/spf13/cobra"
)

func CategoryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "category",
		Short: "Manajemen kategori",
	}

	cmd.AddCommand(
		createCategoryCmd(),
		listCategoryCmd(),
		detailCategoryCmd(),
		updateCategoryCmd(),
		deleteCategoryCmd(),
	)

	return cmd
}

func createCategoryCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "add",
		Short: "Tambah kategori",
		Run: func(cmd *cobra.Command, args []string) {
			db, err := config.ConnectDB()
			if err != nil {
				fmt.Println("DB error:", err)
				return
			}

			svc := service.NewCategoryService(
				repository.NewCategoryRepository(db),
			)

			name, _ := cmd.Flags().GetString("name")
			desc, _ := cmd.Flags().GetString("desc")

			err = svc.Create(models.Category{
				Name:        name,
				Description: desc,
			})

			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			fmt.Println("Kategori berhasil ditambahkan")
		},
	}

	c.Flags().String("name", "", "Nama kategori")
	c.Flags().String("desc", "", "Deskripsi kategori")
	c.MarkFlagRequired("name")

	return c
}

func listCategoryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Lihat semua kategori",
		Run: func(cmd *cobra.Command, args []string) {
			db, _ := config.ConnectDB()
			svc := service.NewCategoryService(
				repository.NewCategoryRepository(db),
			)

			data, err := svc.GetAll()
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			utils.PrintCategories(data)
		},
	}
}

func detailCategoryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "detail [id]",
		Short: "Detail kategori",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id, _ := strconv.Atoi(args[0])

			db, _ := config.ConnectDB()
			svc := service.NewCategoryService(
				repository.NewCategoryRepository(db),
			)

			data, err := svc.GetByID(id)
			if err != nil {
				fmt.Println("Data tidak ditemukan")
				return
			}

			utils.PrintCategories([]models.Category{data})
		},
	}
}

func updateCategoryCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "update [id]",
		Short: "Update kategori",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id, _ := strconv.Atoi(args[0])

			name, _ := cmd.Flags().GetString("name")
			desc, _ := cmd.Flags().GetString("desc")

			db, _ := config.ConnectDB()
			svc := service.NewCategoryService(
				repository.NewCategoryRepository(db),
			)

			err := svc.Update(models.Category{
				ID:          id,
				Name:        name,
				Description: desc,
			})

			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			fmt.Println("Kategori berhasil diupdate")
		},
	}

	c.Flags().String("name", "", "Nama kategori")
	c.Flags().String("desc", "", "Deskripsi kategori")
	c.MarkFlagRequired("name")

	return c
}

func deleteCategoryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete [id]",
		Short: "Hapus kategori",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id, _ := strconv.Atoi(args[0])

			db, _ := config.ConnectDB()
			svc := service.NewCategoryService(
				repository.NewCategoryRepository(db),
			)

			err := svc.Delete(id)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			fmt.Println("Kategori berhasil dihapus")
		},
	}
}
