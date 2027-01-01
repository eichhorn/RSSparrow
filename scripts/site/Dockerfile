FROM alpine:3.23
RUN apk add --no-cache ca-certificates python3 py3-jwt py3-cryptography
WORKDIR /app
COPY auth.py deliver.py render.py server.py snapshot.py ./
COPY auth_test.py test_*.py workflow.json ./
RUN python3 -B -m unittest discover -p '*test*.py' && rm auth_test.py test_*.py workflow.json
USER 1000:1000
CMD ["python3", "-B", "server.py"]
