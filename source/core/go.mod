module itzstats

go 1.26.0

// TLS und Zertifikate verhalten sich weiter wie bisher, alte Drucker-Firmware braucht das.
godebug default=go1.23

require (
	github.com/eclipse/paho.mqtt.golang v1.5.2 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/hashicorp/errwrap v1.0.0 // indirect
	github.com/hashicorp/go-multierror v1.1.1 // indirect
	github.com/jlaffaye/ftp v0.2.0 // indirect
	go.etcd.io/bbolt v1.3.11 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)
