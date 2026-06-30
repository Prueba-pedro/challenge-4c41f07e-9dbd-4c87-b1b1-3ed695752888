package main

import (
	"fmt"
	"os"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"internal/account"
)

var rootCmd = &cobra.Command{
	Use: "accountcli",
	Short: "CLI para gestión de cuentas bancarias",
	Long: `Herramienta de línea de comandos para crear, leer, actualizar y eliminar cuentas bancarias.`
}

func Execute() {
	err := rootCmd.Execute()
	if err!= nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(account.NewCreateCmd())
	rootCmd.AddCommand(account.NewReadCmd())
	rootCmd.AddCommand(account.NewUpdateCmd())
	rootCmd.AddCommand(account.NewDeleteCmd())
	viper.SetConfigName("config")
	viper.AddConfigPath("$HOME/.accountcli")
	viper.AddConfigPath("./config")
	viper.SetConfigType("yaml")
	err := viper.ReadInConfig()
	if err!= nil {
		fmt.Println("Config file not found...")
	}
}