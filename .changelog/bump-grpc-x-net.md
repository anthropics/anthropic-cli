chore(deps): bump grpc to v1.83.2 and x/net to v0.62.0

With tracing on, at most 64 `BAGGAGE` members are sent, down from 180. A malformed member is now reported on stderr, and the valid ones are still sent.
