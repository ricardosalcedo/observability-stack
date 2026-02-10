const request = require('supertest');
const { app, register } = require('./app');

describe('Node.js Sample App', () => {
  describe('GET /', () => {
    it('should return hello message', async () => {
      const res = await request(app).get('/');
      
      expect(res.statusCode).toBe(200);
      expect(res.body).toHaveProperty('message');
      expect(res.body.message).toBe('Hello from instrumented Node.js app!');
      expect(res.body).toHaveProperty('timestamp');
    });

    it('should return valid JSON with timestamp', async () => {
      const res = await request(app).get('/');
      
      expect(res.statusCode).toBe(200);
      expect(res.type).toMatch(/json/);
      expect(() => new Date(res.body.timestamp)).not.toThrow();
    });
  });

  describe('GET /health', () => {
    it('should return health status', async () => {
      const res = await request(app).get('/health');
      
      expect(res.statusCode).toBe(200);
      expect(res.body).toHaveProperty('status');
      expect(res.body.status).toBe('healthy');
    });

    it('should return uptime', async () => {
      const res = await request(app).get('/health');
      
      expect(res.statusCode).toBe(200);
      expect(res.body).toHaveProperty('uptime');
      expect(typeof res.body.uptime).toBe('number');
      expect(res.body.uptime).toBeGreaterThanOrEqual(0);
    });

    it('should always be available', async () => {
      for (let i = 0; i < 3; i++) {
        const res = await request(app).get('/health');
        expect(res.statusCode).toBe(200);
      }
    });
  });

  describe('GET /metrics', () => {
    it('should return Prometheus metrics', async () => {
      const res = await request(app).get('/metrics');
      
      expect(res.statusCode).toBe(200);
      expect(res.type).toMatch(/text|plain/);
    });

    it('should contain http_requests_total metric', async () => {
      // Make a request first to generate metrics
      await request(app).get('/health');
      
      const res = await request(app).get('/metrics');
      
      expect(res.text).toContain('http_requests_total');
    });

    it('should contain http_request_duration_seconds metric', async () => {
      // Make a request first to generate metrics
      await request(app).get('/health');
      
      const res = await request(app).get('/metrics');
      
      expect(res.text).toContain('http_request_duration_seconds');
    });

    it('should have valid Prometheus format', async () => {
      const res = await request(app).get('/metrics');
      
      expect(res.statusCode).toBe(200);
      // Check for typical Prometheus format: lines starting with # or containing metric=value
      const lines = res.text.split('\n');
      const hasMetrics = lines.some(line => 
        line.startsWith('# TYPE') || line.startsWith('# HELP') || 
        (line.includes('{') && line.includes('}'))
      );
      expect(hasMetrics).toBe(true);
    });
  });

  describe('GET /slow', () => {
    it('should return slow response with delay', async () => {
      const res = await request(app).get('/slow');
      
      expect(res.statusCode).toBe(200);
      expect(res.body).toHaveProperty('message');
      expect(res.body.message).toBe('Slow response');
      expect(res.body).toHaveProperty('delay');
    });

    it('should have delay between 0.5 and 2.5 seconds', async () => {
      const res = await request(app).get('/slow');
      
      expect(res.statusCode).toBe(200);
      const delay = res.body.delay; // in milliseconds
      expect(delay).toBeGreaterThanOrEqual(500);
      expect(delay).toBeLessThanOrEqual(2500);
    });

    it('should take longer than non-slow endpoints', async () => {
      const startSlow = Date.now();
      await request(app).get('/slow');
      const slowDuration = Date.now() - startSlow;
      
      const startFast = Date.now();
      await request(app).get('/');
      const fastDuration = Date.now() - startFast;
      
      expect(slowDuration).toBeGreaterThan(fastDuration);
    });
  });

  describe('GET /error', () => {
    it('should return either success or error', async () => {
      const res = await request(app).get('/error');
      
      expect([200, 500]).toContain(res.statusCode);
    });

    it('should return proper error response on 500', async () => {
      let res;
      let attempts = 0;
      
      // Try multiple times to get a 500 error (30% chance)
      while (attempts < 20 && res?.statusCode !== 500) {
        res = await request(app).get('/error');
        attempts++;
      }
      
      if (res.statusCode === 500) {
        expect(res.body).toHaveProperty('error');
        expect(res.body.error).toBe('Random server error');
      }
    });

    it('should return success message on 200', async () => {
      let res;
      let attempts = 0;
      
      // Try multiple times to get a 200 success
      while (attempts < 20 && res?.statusCode !== 200) {
        res = await request(app).get('/error');
        attempts++;
      }
      
      if (res.statusCode === 200) {
        expect(res.body).toHaveProperty('message');
        expect(res.body.message).toBe('Success!');
      }
    });
  });

  describe('Error Handling', () => {
    it('should return 404 for unknown routes', async () => {
      const res = await request(app).get('/nonexistent');
      
      expect(res.statusCode).toBe(404);
    });

    it('should handle concurrent requests', async () => {
      const responses = await Promise.all([
        request(app).get('/'),
        request(app).get('/health'),
        request(app).get('/metrics'),
      ]);
      
      responses.forEach(res => {
        expect(res.statusCode).toBe(200);
      });
    });
  });

  describe('Middleware and Response Headers', () => {
    it('should have Content-Type header for JSON responses', async () => {
      const res = await request(app).get('/');
      
      expect(res.type).toMatch(/json/);
    });

    it('should handle multiple requests and track metrics', async () => {
      // Make multiple requests
      await request(app).get('/');
      await request(app).get('/health');
      
      // Check metrics
      const metricsRes = await request(app).get('/metrics');
      
      expect(metricsRes.statusCode).toBe(200);
      expect(metricsRes.text).toContain('http_requests_total');
    });
  });
});
