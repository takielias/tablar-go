// Puts the app of one port below /shop at another, beside another website.
// Usage: node proxy.js <port> <port of the app>
import http from 'node:http'

const [port, app] = process.argv.slice(2)

http.createServer((request, response) => {
    if (!/^\/(shop|vendor\/tablar)(\/|\?|$)/.test(request.url)) {
        response.end('Another website')
        return
    }
    const { method, url: path, headers } = request
    const forward = http.request({ host: '127.0.0.1', port: app, method, path, headers }, (answer) => {
        response.writeHead(answer.statusCode, answer.rawHeaders)
        answer.pipe(response)
    })
    forward.on('error', () => response.writeHead(502).end())
    request.pipe(forward)
}).listen(port)
