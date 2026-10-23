from uvicorn.config import Config


async def _app(scope, receive, send):
    return None


def test_console_runtime_has_websocket_protocol() -> None:
    config = Config(_app, ws="auto")
    config.load()

    assert config.ws_protocol_class is not None
