/*
Copyright © 2020 Juliano Martinez <juliano@martinez.io>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package proxy

import (
	"io"
	"net"
)

func copy(src net.Conn, dst net.Conn, e chan<- error) {
	_, err := io.Copy(src, dst)
	e <- err
}

// Bridge relays both directions and closes both connections when either stream ends.
func Bridge(source, destination net.Conn) error {
	results := make(chan error, 2)
	go copy(source, destination, results)
	go copy(destination, source, results)
	err := <-results
	source.Close()
	destination.Close()
	<-results
	return err
}
