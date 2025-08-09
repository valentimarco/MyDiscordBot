import { Hono } from 'hono'
import { html } from 'hono/html'

const app = new Hono<{ Bindings: CloudflareBindings }>()

// GET /u/{hash} - Retrieve shortened URL
app.get('/u/:hash', async (c) => {
  const hash = c.req.param('hash')

  if (!hash) {
    return c.text('No pathVariable', 400)
  }

  const magnet = await c.env.shortUrls.get(hash)

  if (!magnet) {
    return c.text('Not Found', 404)
  }

  //@ts-ignore
  return c.html(
      html`
        <!DOCTYPE html>
      <html lang="en">
      <head>
        <title>Redirect Link for Magnets</title>
        <meta charSet="UTF-8"/>
        <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
        <style>
          body {
            font - family: system-ui, -apple-system, 'Segoe UI', sans-serif;
          text-align: center;
          padding: 2rem;
          margin: 0;
          background-color: #f5f5f5;
          color: #333;
          line-height: 1.6;
        }

          .button {
          display: inline-block;
          padding: 12px 24px;
          font-size: 1rem;
          font-weight: 600;
          text-decoration: none;
          color: white;
          background-color: #2e7d32;
          border-radius: 8px;
          margin-top: 1.5rem;
          box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
          transition: all 0.2s ease;
        }

          .button:hover {
            background - color: #1b5e20;
          transform: translateY(-1px);
          box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
        }

          .instructions {
            max - width: 600px;
          margin: 0 auto;
          text-align: left;
        }

          .instructions ol {
            padding - left: 1.5rem;
        }

          .instructions li {
            margin - bottom: 0.5rem;
        }
        </style>
      </head>
      <body>
      <h1>Redirecting to torrent client...</h1>
          <script>
            window.location.href = "${magnet}"

            // Fallback content after 3 seconds
            setTimeout(() => {
              document.body.innerHTML = \`
                <h2>Were you not redirected automatically?</h2>
                <div class="instructions">
                    <p>This can happen if you don't have a torrent client installed to handle <strong>Magnet Links</strong>.</p>
                    
                    <h3>To fix this:</h3>
                    <ol>
                        <li>Download and install <a href="https://www.fosshub.com/qBittorrent.html" target="_blank" rel="noopener"><strong>qBittorrent</strong></a></li>
                        <li>During installation, allow it to be the default program for <strong>.torrent</strong> files and <strong>Magnet Links</strong></li>
                        <li>Click the button below to try again</li>
                    </ol>
                </div>
                
                <a class="button" href="${magnet}">Try Again</a>
            \`;
            }, 3000);
          </script>
      </body>
      </html>
    `
  )
})

// POST /shorturl - Create shortened URL
app.post('/shorturl', async (c) => {
  const magnet = await c.req.text()

  if (magnet === '') {
    return c.text('No Body', 400)
  }

  // Generate SHA-1 hash
  const hash = [...new Uint8Array(
      await crypto.subtle.digest('SHA-1', new TextEncoder().encode(magnet))
  )]
      .map(b => b.toString(16).padStart(2, '0'))
      .join('')

  // Check if already cached
  const cached = await c.env.shortUrls.getWithMetadata(hash)

  if (cached.value) {
    // @ts-ignore
    return c.text(cached.metadata.url)
  }

  // Create short URL
  const shorturl = new URL(c.req.url).origin + '/u/' + hash

  // Store in KV
  await c.env.shortUrls.put(hash, magnet, {
    metadata: { url: shorturl }
  })

  return c.text(shorturl)
})

// Handle all other routes
app.all('*', (c) => {
  return c.text('Method Not Allowed', 405)
})

export default app
