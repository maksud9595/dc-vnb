const form = document.querySelector("#loginForm");
const errorMessage = document.querySelector("#loginError");
let totpChallenge = "";

fetch("/api/auth/setup/status")
  .then((response) => response.ok ? response.json() : null)
  .then((result) => {
    if (result?.needsSetup) document.querySelector("#initialSetupLink").hidden = false;
  })
  .catch((error) => console.warn("Could not check initial setup status:", error));

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const submitButton = form.querySelector('button[type="submit"]');
  submitButton.disabled = true;
  errorMessage.textContent = "";
  try {
    const values = Object.fromEntries(new FormData(form).entries());
    let endpoint = "/api/auth/login";
    let payload = { login: values.login, password: values.password };
    if (totpChallenge) {
      endpoint = "/api/auth/totp/confirm";
      payload = { challenge: totpChallenge, code: values.code };
    }
    const response = await fetch(endpoint, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    });
    const body = await response.text();
    let result;
    try {
      result = JSON.parse(body);
    } catch {
      throw new Error(`Сервер вернул неподдерживаемый ответ (HTTP ${response.status}). Перезапустите приложение.`);
    }
    if (!response.ok) throw new Error(result.error || "Не удалось выполнить вход");
    if (result.status === "totpRequired") {
      totpChallenge = result.challenge;
      document.querySelector("#totpStep").hidden = false;
      const codeInput = form.querySelector('[name="code"]');
      codeInput.required = true;
      if (result.setupRequired) {
        document.querySelector("#totpSetupInfo").hidden = false;
        document.querySelector("#totpQr").src = `data:image/png;base64,${result.qrPngBase64}`;
        document.querySelector("#totpSecret").textContent = result.secret;
      } else {
        document.querySelector("#totpSetupInfo").hidden = true;
      }
      form.querySelector('[name="password"]').disabled = true;
      submitButton.textContent = "Подтвердить код";
      codeInput.focus();
      submitButton.disabled = false;
      return;
    }
    location.replace("/");
  } catch (error) {
    errorMessage.textContent = error.message || "Не удалось выполнить вход";
    submitButton.disabled = false;
  }
});
