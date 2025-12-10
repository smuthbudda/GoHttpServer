package main

import (
	"fmt"
	"log"
	"net"
	"strings"
)

func main() {
	var port = 3335
	var handlers = make(map[string]HTTPHandler)
	handlers["/test"] = TestRequestHandler
	handlers["/mirror"] = MirrorHandler

	fmt.Printf("Starting the server on port: %d\n", port)
	TcpListener(port, handlers)
}

func TcpListener(port int, handlers map[string]HTTPHandler) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	fmt.Println("Valid Routes: ")
	for key, _ := range handlers {
		fmt.Printf("Registered handler for route: %s\n", key)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err) // Use log.Println instead of Fatal to keep server running
			continue
		}
		go func(c net.Conn) {
			defer c.Close()
			// Read data from the connection
			b := make([]byte, 1024)
			n, err := c.Read(b)
			if err != nil {
				log.Println(err)
				return
			}
			// Copy the byte array into a stream and convert to a string
			var stream = make([]byte, n)
			copy(stream, b)
			var streamString = string(stream)
			var httpContext = ParseRequest(streamString, false)

			// Find the correct handler for the request
			handler, ok := handlers[httpContext.reqType.route]
			if !ok {
				fmt.Printf("Route not found: %s\n", httpContext.reqType.route)
				handler = NotFoundHandler
				var handlerResponse = handler(&httpContext)
				var asHttpResponse = handlerResponse.formattedResponse(string(handlerResponse.body))
				c.Write([]byte(asHttpResponse))
			} else {
				var handlerResponse = handler(&httpContext)
				var asHttpResponse = handlerResponse.formattedResponse(string(handlerResponse.body))
				c.Write([]byte(asHttpResponse))
			}
			c.Close()
		}(conn)
	}
}

func NotFoundHandler(ctx *HTTPContext) HTTPRes {
	return NewResponse(404, []byte("Not Found"))
}

func TestRequestHandler(ctx *HTTPContext) HTTPRes {
	fmt.Println("Handling test request........")
	var res = NewResponse(200, []byte("Test Success"))
	return res
}

func MirrorHandler(ctx *HTTPContext) HTTPRes {
	fmt.Println("Handling mirror request........")
	var res = NewResponse(200, []byte(ctx.body))
	return res
}

func NewResponse(statusCode int, body []byte) HTTPRes {
	return HTTPRes{
		statusCode: statusCode,
		body:       body,
		print: func() {
			fmt.Printf("Status Code: %d\n", statusCode)
		},
		formattedResponse: func(resbody string) string {
			return fmt.Sprintf("HTTP/1.1 %d OK\r\nContent-Length: %d\r\nContent-Type: application/json\r\n\r\n%s", statusCode, len(resbody), resbody)
		},
	}
}

func ParseRequest(req string, print bool) HTTPContext {
	var headers = strings.Split(req, "\r\n")
	var headerMap = make(map[string]string)

	for _, header := range headers {
		if strings.Contains(header, ":") && !strings.Contains(header, "body") {
			parts := strings.Split(header, ":")
			headerMap[parts[0]] = parts[1]
		}
	}

	var body = headers[len(headers)-1]
	if print {
		for key, value := range headerMap {
			fmt.Printf("|    %s: %s\n", key, value)
		}
		fmt.Printf("\r\n|    Body: %s", body)
	}
	var reqType = parseRequestType(req)
	return HTTPContext{
		headers: headerMap,
		body:    body,
		req:     req,
		reqType: reqType,
	}
}

func parseRequestType(req string) HTTPReqType {
	var reqType HTTPReqType
	var url string
	var route string

	if strings.Contains(req, "GET") {
		reqType.reqType = "GET"
	} else if strings.Contains(req, "POST") {
		reqType.reqType = "POST"
	} else if strings.Contains(req, "PUT") {
		reqType.reqType = "PUT"
	} else if strings.Contains(req, "DELETE") {
		reqType.reqType = "DELETE"
	}

	if strings.Contains(req, "/") {
		var splitReq = strings.Split(req, " ")
		url = splitReq[1]
		route = splitReq[1]
	}

	reqType.url = url
	reqType.route = route

	return reqType
}

type HTTPHandler func(ctx *HTTPContext) HTTPRes

type HTTPContext struct {
	req     string
	headers map[string]string
	reqType HTTPReqType
	body    string
	print   func()
}

type HTTPReqType struct {
	url     string
	reqType string
	route   string
}

type HTTPRes struct {
	statusCode        int
	body              []byte
	print             func()
	formattedResponse func(string) string
}
