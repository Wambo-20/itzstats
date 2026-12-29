package main

// NAS, Pi und Android erfassen kein Moonraker. Solche Drucker werden beim
// Wiederherstellen übersprungen und genannt; ihre Druckhistorie bleibt erhalten.
func init() { delete(backupBrands, "moonraker") }
