const http = require('http');

const TARGET_URL = process.env.TARGET_URL || 'http://localhost:3000';
const REQUESTS_PER_SECOND = 5;
const ENDPOINTS = ['/', '/health', '/slow', '/error'];

function makeRequest(endpoint) {
  const url = new URL(endpoint, TARGET_URL);
  
  const req = http.get(url, (res) => {
    let data = '';
    res.on('data', (chunk) => data += chunk);
    res.on('end', () => {
      console.log(`${new Date().toISOString()} - ${endpoint} - ${res.statusCode}`);
    });
  });
  
  req.on('error', (err) => {
    console.error(`Error: ${err.message}`);
  });
  
  req.setTimeout(5000, () => {
    req.destroy();
    console.error(`Timeout for ${endpoint}`);
  });
}

function generateLoad() {
  const endpoint = ENDPOINTS[Math.floor(Math.random() * ENDPOINTS.length)];
  makeRequest(endpoint);
}

console.log(`Starting load generator targeting ${TARGET_URL}`);
console.log(`Generating ${REQUESTS_PER_SECOND} requests per second`);

setInterval(generateLoad, 1000 / REQUESTS_PER_SECOND);