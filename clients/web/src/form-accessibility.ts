/**
 * Synchronizes native `:user-invalid` validation styling with programmatic
 * ARIA state (`aria-invalid`, dynamic `aria-describedby`, and a single polite
 * live region), plus a WeakMap fallback when `:user-invalid` is unsupported.
 */

type FormField = HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement;

function isFormField(target: EventTarget | null): target is FormField {
  return (
    target instanceof HTMLElement &&
    target.matches("input, select, textarea") &&
    target.hasAttribute("data-error")
  );
}

function linkError(field: FormField, shown: boolean): void {
  const errorId = field.dataset.error;
  if (!errorId) return;

  const existing = (field.getAttribute("aria-describedby") ?? "")
    .split(/\s+/)
    .filter((id) => id.length > 0 && id !== errorId);

  if (shown) {
    existing.push(errorId);
  }

  if (existing.length > 0) {
    field.setAttribute("aria-describedby", existing.join(" "));
  } else {
    field.removeAttribute("aria-describedby");
  }
}

function spokenText(node: Element): string {
  const clone = node.cloneNode(true) as Element;
  clone.querySelectorAll('[aria-hidden="true"]').forEach((el) => el.remove());
  clone.querySelectorAll('[role="img"][aria-label]').forEach((el) => {
    el.replaceWith(`${el.getAttribute("aria-label") ?? ""}: `);
  });
  return (clone.textContent ?? "").replace(/\s+/g, " ").trim();
}

export function initFormAccessibility(root: Document | HTMLElement = document): () => void {
  const supportsUserInvalid =
    typeof CSS !== "undefined" &&
    typeof CSS.supports === "function" &&
    CSS.supports("selector(:user-invalid)");

  const doc = "createElement" in root ? root : root.ownerDocument;
  const announcer = doc.createElement("div");
  announcer.setAttribute("aria-live", "polite");
  announcer.className = "visually-hidden";
  doc.body.append(announcer);

  let announceTimer: ReturnType<typeof setTimeout> | undefined;
  let announcedField: FormField | null = null;
  const flagged = new WeakSet<FormField>();
  const announced = new WeakSet<FormField>();
  const dirtyState = new WeakMap<FormField, { hasInteracted: boolean; hasBlurred: boolean }>();

  const announceError = (field: FormField) => {
    const errorId = field.dataset.error;
    if (!errorId) return;
    const errorEl = doc.getElementById(errorId);
    if (!errorEl) return;

    const labelEl = field.labels?.[0];
    const prefix = labelEl ? `${spokenText(labelEl)}: ` : "";

    if (announceTimer !== undefined) {
      clearTimeout(announceTimer);
    }
    announcer.textContent = "";
    announcedField = field;
    announceTimer = setTimeout(() => {
      announcer.textContent = prefix + spokenText(errorEl);
    }, 500);
  };

  const applyInvalidState = (field: FormField, invalid: boolean, announce: boolean) => {
    if (!supportsUserInvalid) {
      field.classList.toggle("user-invalid-fallback", invalid);
      field.classList.toggle("user-valid-fallback", !invalid);
    }

    if (invalid) {
      if (announce && !announced.has(field)) {
        announceError(field);
        announced.add(field);
      }
      field.setAttribute("aria-invalid", "true");
      linkError(field, true);
      flagged.add(field);
    } else if (flagged.has(field) || field.getAttribute("aria-invalid") !== "true") {
      field.setAttribute("aria-invalid", "false");
      linkError(field, false);
      flagged.delete(field);
      announced.delete(field);
      if (announcedField === field) {
        if (announceTimer !== undefined) {
          clearTimeout(announceTimer);
        }
        announcer.textContent = "";
      }
    }
  };

  const syncNative = (field: FormField, announce = false) => {
    let invalid = false;
    try {
      invalid = field.matches(":user-invalid");
    } catch {
      invalid = !field.validity.valid;
    }
    applyInvalidState(field, invalid, announce);
  };

  const fields = root.querySelectorAll<FormField>(
    "input[data-error], select[data-error], textarea[data-error]",
  );
  fields.forEach((field) => {
    field.setAttribute("aria-invalid", "false");
  });

  const onBlur = (event: Event) => {
    if (!isFormField(event.target)) return;
    if (supportsUserInvalid) {
      syncNative(event.target, true);
      return;
    }
    const state = dirtyState.get(event.target) ?? { hasInteracted: false, hasBlurred: false };
    state.hasBlurred = true;
    dirtyState.set(event.target, state);
    if (state.hasInteracted) {
      applyInvalidState(event.target, !event.target.validity.valid, true);
    }
  };

  const onInput = (event: Event) => {
    if (!isFormField(event.target)) return;
    if (supportsUserInvalid) {
      if (event.target.hasAttribute("aria-invalid")) {
        syncNative(event.target, false);
      }
      return;
    }
    const state = dirtyState.get(event.target) ?? { hasInteracted: false, hasBlurred: false };
    state.hasInteracted = true;
    dirtyState.set(event.target, state);
    if (state.hasBlurred) {
      applyInvalidState(event.target, !event.target.validity.valid, false);
    }
  };

  const onChange = (event: Event) => {
    if (!isFormField(event.target)) return;
    if (supportsUserInvalid) {
      syncNative(event.target, true);
      return;
    }
    const state = dirtyState.get(event.target) ?? { hasInteracted: false, hasBlurred: false };
    state.hasInteracted = true;
    dirtyState.set(event.target, state);
    if (state.hasBlurred) {
      applyInvalidState(event.target, !event.target.validity.valid, true);
    }
  };

  const onInvalid = (event: Event) => {
    if (!isFormField(event.target)) return;
    announced.add(event.target);
    if (supportsUserInvalid) {
      syncNative(event.target, false);
      return;
    }
    dirtyState.set(event.target, { hasInteracted: true, hasBlurred: true });
    applyInvalidState(event.target, true, false);
  };

  const onReset = (event: Event) => {
    if (!(event.target instanceof HTMLFormElement)) return;
    const controls = Array.from(event.target.elements);
    setTimeout(() => {
      for (const control of controls) {
        if (!isFormField(control)) continue;
        dirtyState.delete(control);
        control.classList.remove("user-invalid-fallback", "user-valid-fallback");
        flagged.delete(control);
        announced.delete(control);
        control.setAttribute("aria-invalid", "false");
        linkError(control, false);
      }
    });
  };

  root.addEventListener("blur", onBlur, true);
  root.addEventListener("input", onInput);
  root.addEventListener("change", onChange, true);
  root.addEventListener("invalid", onInvalid, true);
  root.addEventListener("reset", onReset, true);

  return () => {
    if (announceTimer !== undefined) {
      clearTimeout(announceTimer);
    }
    root.removeEventListener("blur", onBlur, true);
    root.removeEventListener("input", onInput);
    root.removeEventListener("change", onChange, true);
    root.removeEventListener("invalid", onInvalid, true);
    root.removeEventListener("reset", onReset, true);
    announcer.remove();
  };
}

export function initPasswordToggles(root: Document | HTMLElement = document): void {
  const buttons = root.querySelectorAll<HTMLButtonElement>("[data-password-toggle]");
  for (const button of buttons) {
    const targetId = button.dataset.passwordToggle;
    if (!targetId) continue;
    const doc = "getElementById" in root ? root : root.ownerDocument;
    const input = doc.getElementById(targetId);
    if (!(input instanceof HTMLInputElement)) continue;

    button.addEventListener("click", () => {
      const reveal = input.type === "password";
      input.type = reveal ? "text" : "password";
      button.setAttribute("aria-pressed", String(reveal));
      button.setAttribute("aria-label", reveal ? "Hide password" : "Show password");
      button.dataset.revealed = String(reveal);
    });
  }
}
