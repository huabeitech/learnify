FROM python:3.12-slim@sha256:df5f432ededef71dda688441d1e57f631b2427541ac6cce5cf65da41745d3f76
RUN python -c 'import ctypes; ctypes.CDLL("libseccomp.so.2")' && touch /tmp/.keep
COPY --chmod=0444 runner.py /opt/runner.py
