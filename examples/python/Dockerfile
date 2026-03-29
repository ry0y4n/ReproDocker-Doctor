FROM python:3.11-slim

RUN apt-get update && apt-get install -y curl

COPY <<EOF /app/hello.py
print("Hello, World!")
EOF

RUN python -c "import compileall; compileall.compile_dir('/app')"

CMD ["python", "/app/hello.py"]
