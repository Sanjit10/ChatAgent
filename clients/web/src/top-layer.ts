/**
 * Native `<dialog>` helpers (light-dismiss fallback & animated top-layer exit
 * fallback) plus a responsive sidebar / mobile drawer controller.
 */

let supportsDisplayTransition: boolean | undefined;

function canTransitionDisplay(): boolean {
  if (supportsDisplayTransition !== undefined) {
    return supportsDisplayTransition;
  }
  if (
    typeof window === "undefined" ||
    !window.CSS?.supports?.("transition-behavior", "allow-discrete") ||
    !document.body
  ) {
    return false;
  }
  const probe = document.createElement("div");
  probe.style.cssText = "transition: display 1s allow-discrete !important; display: block;";
  document.body.appendChild(probe);
  getComputedStyle(probe).display;
  probe.style.display = "none";
  supportsDisplayTransition = getComputedStyle(probe).display === "block";
  probe.remove();
  return supportsDisplayTransition;
}

export function supportsTopLayerExit(): boolean {
  return (
    typeof window !== "undefined" &&
    Boolean(window.CSS?.supports?.("overlay", "auto")) &&
    canTransitionDisplay()
  );
}

export async function closeDialogWithAnimation(
  dialog: HTMLDialogElement,
  returnValue?: string,
): Promise<void> {
  if (!dialog.open) return;

  if (!supportsTopLayerExit() && typeof dialog.getAnimations === "function") {
    dialog.setAttribute("data-closing", "");
    const animations = dialog.getAnimations({ subtree: true });
    if (animations.length > 0) {
      await Promise.race([
        Promise.allSettled(animations.map((animation) => animation.finished)),
        new Promise((resolve) => setTimeout(resolve, 600)),
      ]);
    }
    if (!dialog.hasAttribute("data-closing")) return;
    dialog.removeAttribute("data-closing");
  }

  dialog.close(returnValue);
}

export function enhanceModalDialog(dialog: HTMLDialogElement): void {
  // Light-dismiss fallback when `<dialog closedby="any">` is not supported.
  if (
    dialog.getAttribute("closedby") === "any" &&
    typeof HTMLDialogElement !== "undefined" &&
    !("closedBy" in HTMLDialogElement.prototype)
  ) {
    const isOutside = (event: PointerEvent) => {
      const rect = dialog.getBoundingClientRect();
      return (
        event.clientX < rect.left ||
        event.clientX > rect.right ||
        event.clientY < rect.top ||
        event.clientY > rect.bottom
      );
    };

    let pressedOutside = false;
    dialog.addEventListener("pointerdown", (event) => {
      pressedOutside = isOutside(event);
    });
    dialog.addEventListener("pointerup", (event) => {
      if (pressedOutside && isOutside(event)) {
        void closeDialogWithAnimation(dialog, "");
      }
      pressedOutside = false;
    });
  }

  // Intercept native cancel (Esc / closedby) to run exit animation fallback.
  dialog.addEventListener("cancel", (event) => {
    if (!supportsTopLayerExit() && event.cancelable) {
      event.preventDefault();
      void closeDialogWithAnimation(dialog, "");
    }
  });
}

export interface DrawerController {
  open(): void;
  close(): void;
  isDrawerMode(): boolean;
}

export function createSidebarDrawer(options: {
  sidebar: HTMLElement;
  openButton: HTMLButtonElement;
  closeButton: HTMLButtonElement;
  inertTarget: HTMLElement;
  breakpointQuery?: string;
}): DrawerController {
  const {
    sidebar,
    openButton,
    closeButton,
    inertTarget,
    breakpointQuery = "(max-width: 53.75rem)",
  } = options;

  const mediaQuery =
    typeof window !== "undefined" && typeof window.matchMedia === "function"
      ? window.matchMedia(breakpointQuery)
      : null;

  const supportsPopover =
    typeof HTMLElement !== "undefined" &&
    typeof sidebar.showPopover === "function" &&
    typeof sidebar.hidePopover === "function";

  let drawerOpen = false;

  const isDrawerMode = () => Boolean(mediaQuery?.matches);

  const syncMode = () => {
    if (isDrawerMode()) {
      sidebar.setAttribute("role", "dialog");
      sidebar.dataset.drawerMode = "true";
      if (supportsPopover) {
        sidebar.setAttribute("popover", "manual");
      }
    } else {
      if (drawerOpen) {
        close();
      }
      sidebar.removeAttribute("role");
      sidebar.removeAttribute("aria-modal");
      sidebar.removeAttribute("popover");
      delete sidebar.dataset.drawerMode;
      delete sidebar.dataset.drawerOpen;
      inertTarget.inert = false;
      openButton.setAttribute("aria-expanded", "false");
    }
  };

  const open = () => {
    if (!isDrawerMode() || drawerOpen) return;
    drawerOpen = true;
    sidebar.setAttribute("aria-modal", "true");
    sidebar.dataset.drawerOpen = "true";
    inertTarget.inert = true;
    openButton.setAttribute("aria-expanded", "true");

    if (supportsPopover) {
      try {
        sidebar.showPopover();
      } catch {
        // Already open or unsupported in test environment.
      }
    }

    closeButton.focus();
  };

  const close = () => {
    if (!drawerOpen) return;
    drawerOpen = false;
    delete sidebar.dataset.drawerOpen;
    sidebar.removeAttribute("aria-modal");
    inertTarget.inert = false;
    openButton.setAttribute("aria-expanded", "false");

    if (supportsPopover) {
      try {
        sidebar.hidePopover();
      } catch {
        // Already closed.
      }
    }

    if (isDrawerMode()) {
      openButton.focus();
    }
  };

  openButton.addEventListener("click", open);
  closeButton.addEventListener("click", close);

  sidebar.addEventListener("click", (event) => {
    // Backdrop click on the outer drawer wrapper closes the drawer.
    if (drawerOpen && event.target === sidebar) {
      close();
    }
  });

  document.addEventListener("keydown", (event) => {
    if (drawerOpen && event.key === "Escape") {
      event.preventDefault();
      close();
    }
  });

  mediaQuery?.addEventListener("change", syncMode);
  syncMode();

  return { open, close, isDrawerMode };
}
