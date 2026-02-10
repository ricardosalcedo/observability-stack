from flask import Flask, jsonify, request, Response
from opentelemetry import trace
from opentelemetry.exporter.otlp.proto.http.trace_exporter import OTLPSpanExporter
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor
from opentelemetry.instrumentation.flask import FlaskInstrumentor
from opentelemetry.instrumentation.requests import RequestsInstrumentor
from prometheus_client import Counter, Histogram, generate_latest
import time
import random
import os

# Initialize OpenTelemetry - skip in test mode
def init_tracer(skip=False):
    if skip:
        return None
    
    trace.set_tracer_provider(TracerProvider())
    tracer = trace.get_tracer(__name__)

    otlp_exporter = OTLPSpanExporter(
        endpoint=os.getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318") + "/v1/traces"
    )
    span_processor = BatchSpanProcessor(otlp_exporter)
    trace.get_tracer_provider().add_span_processor(span_processor)
    
    return tracer

# Prometheus metrics
REQUEST_COUNT = Counter('http_requests_total', 'Total HTTP requests', ['method', 'endpoint', 'status'])
REQUEST_LATENCY = Histogram('http_request_duration_seconds', 'HTTP request latency')

def create_app(testing=False):
    app = Flask(__name__)
    
    if testing:
        app.config['TESTING'] = True
        tracer = None
    else:
        tracer = init_tracer(skip=False)

    # Instrument Flask
    FlaskInstrumentor().instrument_app(app)
    RequestsInstrumentor().instrument()

    @app.before_request
    def before_request():
        app.start_time = time.time()

    @app.after_request
    def after_request(response):
        try:
            REQUEST_COUNT.labels(
                method=request.method,
                endpoint=request.endpoint or 'unknown',
                status=response.status_code
            ).inc()
            
            if hasattr(app, 'start_time'):
                REQUEST_LATENCY.observe(time.time() - app.start_time)
        except Exception:
            pass  # Ignore metric errors in tests
        
        return response

    @app.route('/')
    def hello():
        if tracer:
            with tracer.start_as_current_span("hello_endpoint"):
                return jsonify({
                    'message': 'Hello from Python Flask app!',
                    'service': 'python-flask-app',
                    'timestamp': time.time()
                })
        else:
            return jsonify({
                'message': 'Hello from Python Flask app!',
                'service': 'python-flask-app',
                'timestamp': time.time()
            })

    @app.route('/health')
    def health():
        return jsonify({'status': 'healthy', 'service': 'python-flask-app'})

    @app.route('/slow')
    def slow():
        delay = random.uniform(0.5, 2.0)
        if tracer:
            with tracer.start_as_current_span("slow_endpoint") as span:
                span.set_attribute("delay_seconds", delay)
                time.sleep(delay)
        else:
            time.sleep(delay)
        return jsonify({'message': 'Slow response', 'delay': delay})

    @app.route('/error')
    def error():
        if random.random() < 0.3:
            if tracer:
                with tracer.start_as_current_span("error_endpoint") as span:
                    span.set_attribute("error", True)
            return jsonify({'error': 'Random server error'}), 500
        return jsonify({'message': 'Success!'})

    @app.route('/metrics')
    def metrics():
        return Response(generate_latest(), mimetype='text/plain; version=0.0.4; charset=utf-8')

    return app

# Create default app instance for running
app = create_app(testing=False)

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=3002, debug=True)
