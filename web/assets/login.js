const form = document.querySelector("#loginForm");
const errorMessage = document.querySelector("#loginError");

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
    const response = await fetch("/api/auth/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(Object.fromEntries(new FormData(form).entries()))
    });
    const body = await response.text();
    let result;
    try {
      result = JSON.parse(body);
    } catch {
      throw new Error(`Сервер вернул неподдерживаемый ответ (HTTP ${response.status}). Перезапустите приложение.`);
    }
    if (!response.ok) throw new Error(result.error || "Не удалось выполнить вход");
    location.replace("/");
  } catch (error) {
    errorMessage.textContent = error.message || "Не удалось выполнить вход";
    submitButton.disabled = false;
  }
});
