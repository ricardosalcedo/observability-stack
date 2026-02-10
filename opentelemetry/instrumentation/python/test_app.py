import pytest
import json
import time
from app import create_app

@pytest.fixture
def app():
    """Create application for testing."""
    app = create_app(testing=True)
    return app

@pytest.fixture
def client(app):
    """A test client for the app."""
    return app.test_client()

class TestRootEndpoint:
    """Tests for the root endpoint."""
    
    def test_hello_response(self, client):
        """Test that hello endpoint returns correct response."""
        response = client.get('/')
        
        assert response.status_code == 200
        data = json.loads(response.data)
        assert data['message'] == 'Hello from Python Flask app!'
        assert data['service'] == 'python-flask-app'
        assert 'timestamp' in data
    
    def test_hello_content_type(self, client):
        """Test that response is JSON."""
        response = client.get('/')
        
        assert response.content_type == 'application/json'
    
    def test_hello_multiple_calls(self, client):
        """Test that endpoint works consistently."""
        for _ in range(3):
            response = client.get('/')
            assert response.status_code == 200

class TestHealthEndpoint:
    """Tests for the health check endpoint."""
    
    def test_health_check(self, client):
        """Test that health endpoint returns healthy status."""
        response = client.get('/health')
        
        assert response.status_code == 200
        data = json.loads(response.data)
        assert data['status'] == 'healthy'
        assert data['service'] == 'python-flask-app'
    
    def test_health_always_available(self, client):
        """Test that health endpoint is always available."""
        for _ in range(5):
            response = client.get('/health')
            assert response.status_code == 200
    
    def test_health_response_format(self, client):
        """Test health response has expected format."""
        response = client.get('/health')
        data = json.loads(response.data)
        
        assert isinstance(data, dict)
        assert 'status' in data
        assert 'service' in data

class TestMetricsEndpoint:
    """Tests for the Prometheus metrics endpoint."""
    
    def test_metrics_endpoint_available(self, client):
        """Test that metrics endpoint is accessible."""
        response = client.get('/metrics')
        
        assert response.status_code == 200
    
    def test_metrics_content_type(self, client):
        """Test that metrics returns proper content type."""
        response = client.get('/metrics')
        
        assert 'text/plain' in response.content_type or 'application/octet-stream' in response.content_type
    
    def test_metrics_has_prometheus_format(self, client):
        """Test that metrics response has Prometheus format."""
        # Make a request first to generate metrics
        client.get('/health')
        
        response = client.get('/metrics')
        metrics_text = response.data.decode('utf-8')
        
        # Check for Prometheus format indicators
        assert '# HELP' in metrics_text or '# TYPE' in metrics_text or '{' in metrics_text
    
    def test_metrics_includes_request_counter(self, client):
        """Test that metrics include request counter."""
        # Make a request
        client.get('/health')
        
        response = client.get('/metrics')
        metrics_text = response.data.decode('utf-8')
        
        assert 'http_requests_total' in metrics_text

class TestSlowEndpoint:
    """Tests for the slow endpoint."""
    
    def test_slow_response(self, client):
        """Test that slow endpoint returns response."""
        response = client.get('/slow')
        
        assert response.status_code == 200
        data = json.loads(response.data)
        assert data['message'] == 'Slow response'
        assert 'delay' in data
    
    def test_slow_delay_range(self, client):
        """Test that slow endpoint has delay in expected range."""
        response = client.get('/slow')
        data = json.loads(response.data)
        delay = data['delay']
        
        assert isinstance(delay, (int, float))
        assert delay >= 0.5
        assert delay <= 2.0
    
    def test_slow_endpoint_is_slower(self, client):
        """Test that slow endpoint takes longer than fast endpoint."""
        start_slow = time.time()
        client.get('/slow')
        slow_duration = time.time() - start_slow
        
        start_fast = time.time()
        client.get('/health')
        fast_duration = time.time() - start_fast
        
        assert slow_duration > fast_duration
    
    def test_slow_multiple_calls(self, client):
        """Test multiple calls to slow endpoint."""
        delays = []
        for _ in range(3):
            response = client.get('/slow')
            data = json.loads(response.data)
            delays.append(data['delay'])
        
        # All should be in valid range
        for delay in delays:
            assert delay >= 0.5
            assert delay <= 2.0

class TestErrorEndpoint:
    """Tests for the error handling endpoint."""
    
    def test_error_endpoint_returns_valid_response(self, client):
        """Test that error endpoint returns valid status codes."""
        response = client.get('/error')
        
        assert response.status_code in [200, 500]
    
    def test_error_response_structure_on_success(self, client):
        """Test success response structure."""
        # Try multiple times to get a success response
        for _ in range(10):
            response = client.get('/error')
            if response.status_code == 200:
                data = json.loads(response.data)
                assert data['message'] == 'Success!'
                break
    
    def test_error_response_structure_on_error(self, client):
        """Test error response structure."""
        # Try multiple times to get an error response
        for _ in range(20):
            response = client.get('/error')
            if response.status_code == 500:
                data = json.loads(response.data)
                assert 'error' in data
                assert data['error'] == 'Random server error'
                break
    
    def test_error_handling(self, client):
        """Test that endpoint handles both success and errors."""
        responses = []
        for _ in range(10):
            response = client.get('/error')
            responses.append(response.status_code)
        
        # Should have gotten both 200 and potentially 500
        assert 200 in responses

class TestErrorHandling:
    """Tests for general error handling."""
    
    def test_404_on_unknown_route(self, client):
        """Test that unknown routes return 404."""
        response = client.get('/nonexistent')
        
        assert response.status_code == 404
    
    def test_concurrent_requests(self, client):
        """Test handling multiple concurrent-like requests."""
        endpoints = ['/', '/health', '/metrics']
        responses = []
        
        for endpoint in endpoints:
            response = client.get(endpoint)
            responses.append(response.status_code)
        
        assert all(status == 200 for status in responses)

class TestRequestMetrics:
    """Tests for request metrics tracking."""
    
    def test_metrics_after_requests(self, client):
        """Test that metrics are tracked after requests."""
        # Make requests
        client.get('/')
        client.get('/health')
        
        # Check metrics
        response = client.get('/metrics')
        assert response.status_code == 200
    
    def test_different_endpoints_tracked(self, client):
        """Test that different endpoints are tracked."""
        # Make requests to different endpoints
        client.get('/')
        client.get('/health')
        client.get('/error')
        
        # Metrics should be available
        response = client.get('/metrics')
        assert response.status_code == 200
        metrics_text = response.data.decode('utf-8')
        assert 'http_requests_total' in metrics_text

class TestResponseFormat:
    """Tests for response format and content."""
    
    def test_json_responses_valid(self, client):
        """Test that JSON responses are valid JSON."""
        endpoints = ['/', '/health']
        
        for endpoint in endpoints:
            response = client.get(endpoint)
            assert response.status_code == 200
            # This will raise if invalid JSON
            json.loads(response.data)
    
    def test_timestamp_in_root_response(self, client):
        """Test that root response includes timestamp."""
        response = client.get('/')
        data = json.loads(response.data)
        
        assert 'timestamp' in data
        assert isinstance(data['timestamp'], (int, float))
