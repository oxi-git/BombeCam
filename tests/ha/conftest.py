"""Shared fixtures for the BombeCam tests."""

from __future__ import annotations

# pycares starts a process-lifetime daemon thread the first time a DNS
# channel is destroyed; the check for lingering threads in
# pytest-homeassistant-custom-component then flags whichever test tripped it.
# Warm it up at import so it exists before the baseline snapshot.
try:
    import pycares

    pycares.Channel().close()
except Exception:
    pass

from collections.abc import Iterator
from contextlib import ExitStack
from unittest.mock import AsyncMock, patch

import pytest
from pytest_homeassistant_custom_component.common import MockConfigEntry

from custom_components.bombecam.api import (
    BombeCamClient,
    CameraInfo,
    GatewayData,
    GatewayInfo,
)
from custom_components.bombecam.const import CONF_TOKEN, CONF_URL, DOMAIN

pytest_plugins = "pytest_homeassistant_custom_component"

BASE_URL = "http://192.0.2.10:8654"
TOKEN = "test-token"
RTSP_URL = "rtsp://192.0.2.10:8554/ingresso"
STILL_IMAGE_URL = f"{BASE_URL}/api/v1/cameras/cam1/snapshot.jpg"
LATEST_RECORDING_URL = f"{BASE_URL}/api/v1/recordings/download?path=cam1%2F2026-11-13_10-00-00.mp4"


@pytest.fixture(autouse=True)
def auto_enable_custom_integrations(
    enable_custom_integrations: None,
) -> Iterator[None]:
    """Load custom integrations in every test."""
    yield


@pytest.fixture
def gateway_data() -> GatewayData:
    """Return one gateway with a single camera."""
    return GatewayData(
        gateway=GatewayInfo(base_url=BASE_URL),
        cameras={
            "cam1": CameraInfo(
                uuid="cam1",
                name="Ingresso",
                model="WS03",
                streaming=True,
                rtsp_url=RTSP_URL,
                still_image_url=STILL_IMAGE_URL,
                stream_name="ingresso",
                recording_available=True,
                latest_recording_url=LATEST_RECORDING_URL,
            )
        },
    )


@pytest.fixture
def mock_client(gateway_data: GatewayData) -> Iterator[dict[str, AsyncMock]]:
    """Replace every gateway call with an AsyncMock.

    The mocks are class attributes, so they receive the arguments exactly as
    the integration passes them (no bound ``self``).
    """
    mocks = {
        "async_validate": AsyncMock(return_value=gateway_data),
        "async_get_gateway": AsyncMock(return_value=gateway_data),
        "async_get_shadow": AsyncMock(return_value={}),
        "async_ptz": AsyncMock(return_value={}),
        "async_control": AsyncMock(return_value={}),
        "async_generate_token": AsyncMock(return_value=TOKEN),
    }
    with ExitStack() as stack:
        for name, mock in mocks.items():
            if name == "async_generate_token":
                stack.enter_context(
                    patch(
                        "custom_components.bombecam.config_flow.async_generate_token",
                        mock,
                    )
                )
            else:
                stack.enter_context(
                    patch.object(BombeCamClient, name, mock)
                )
        yield mocks


@pytest.fixture
def entry_factory(hass):
    """Return a factory that creates a configured BombeCam entry."""

    def _create(**kwargs) -> MockConfigEntry:
        entry = MockConfigEntry(
            domain=DOMAIN,
            title="BombeCam (192.0.2.10:8654)",
            data={CONF_URL: BASE_URL, CONF_TOKEN: TOKEN},
            unique_id=BASE_URL,
            **kwargs,
        )
        entry.add_to_hass(hass)
        return entry

    return _create


@pytest.fixture
def bombecam_entry(entry_factory) -> MockConfigEntry:
    """Return a configured BombeCam entry added to the test hass."""
    return entry_factory()
