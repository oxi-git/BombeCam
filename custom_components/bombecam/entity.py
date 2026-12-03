"""Shared entity for BombeCam cameras."""

from __future__ import annotations

from typing import Generic, TypeVar

from homeassistant.helpers.device_registry import DeviceInfo
from homeassistant.helpers.update_coordinator import CoordinatorEntity

from .api import CameraRuntime
from .const import DOMAIN, MANUFACTURER
from .coordinator import BombeCamCoordinator

_T = TypeVar("_T")


class OptimisticState(Generic[_T]):
    """Track an optimistic value against the camera's shadow readback.

    The camera can lag behind or miss a command, so a value that did not
    change since the command must not flip the entity back. A readback that
    changed comes from the camera or from another client and wins.
    """

    def __init__(self) -> None:
        self.optimistic: _T | None = None
        self.last_reported: _T | None = None

    def current(self, reported: _T | None) -> _T | None:
        """The value to show: the command in flight, else the readback, else stale."""
        if self.optimistic is not None:
            return self.optimistic
        return reported if reported is not None else self.last_reported

    def clear(self) -> None:
        """Drop the optimistic value (command failed)."""
        self.optimistic = None

    def begin(self, value: _T) -> None:
        """Mark a command as in flight."""
        self.optimistic = value

    def reconcile(self, reported: _T | None) -> None:
        """Fold a fresh readback into the state."""
        if reported is None:
            return
        if self.optimistic is not None:
            if reported == self.optimistic:
                self.optimistic = None
            elif self.last_reported is not None and reported != self.last_reported:
                self.optimistic = None
        self.last_reported = reported


class BombeCamEntity(CoordinatorEntity[BombeCamCoordinator]):
    """One entity attached to one camera device."""

    _attr_has_entity_name = True

    def __init__(self, coordinator: BombeCamCoordinator, camera_uuid: str) -> None:
        super().__init__(coordinator)
        self._camera_uuid = camera_uuid

    @property
    def camera(self) -> CameraRuntime | None:
        """The camera and its shadow state, or None if it disappeared."""
        return self.coordinator.runtime(self._camera_uuid)

    @property
    def available(self) -> bool:
        """Available only while the camera is still reported by the gateway."""
        return super().available and self.camera is not None

    @property
    def device_info(self) -> DeviceInfo:
        """Group every entity of this camera under one device."""
        camera = self.camera
        name = camera.info.name if camera else self._camera_uuid
        model = camera.info.model if camera and camera.info.model else "Camera"
        return DeviceInfo(
            identifiers={(DOMAIN, self._camera_uuid)},
            manufacturer=MANUFACTURER,
            model=model,
            name=name,
            configuration_url=f"{self.coordinator.client.base_url}/",
        )
