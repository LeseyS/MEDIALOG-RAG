FROM python:3.11-slim

ENV PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1 \
    HF_HOME=/models \
    MEDIALOG_EMBEDDING_DEVICE=cpu

WORKDIR /app

COPY pyproject.toml ./
COPY medialog_prep ./medialog_prep

RUN pip install --index-url https://download.pytorch.org/whl/cpu torch \
 && pip install .

EXPOSE 8081

CMD ["python", "-m", "medialog_prep.service"]
