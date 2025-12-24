package main

func main() {
	Execute()
}
func init() {
	rootCmd.AddCommand(grpcCmd)
	rootCmd.AddCommand(progressCmd)
	rootCmd.AddCommand(notifySubscribeCmd)
	rootCmd.AddCommand(mangaSearchCmd)
	rootCmd.AddCommand(RegisterCmd)
	rootCmd.AddCommand(syncCmd)
	rootCmd.AddCommand(serverCmd)
	serverCmd.AddCommand(serverStartCmd)
	mangaCmd.AddCommand(mangaSearchCmd)
	rootCmd.AddCommand(mangaCmd)
	

}
