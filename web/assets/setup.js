const form = document.querySelector("#setupForm");
const errorMessage = document.querySelector("#setupError");

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const values = Object.fromEntries(new FormData(form).entries());
  if (values.password !== values.passwordConfirm) {
    errorMessage.textContent = "Пароли не совпадают";
    return;
  }
  delete values.passwordConfirm;
  const submitButton = form.querySelector('button[type="submit"]');
  submitButton.disabled = true;
  errorMessage.textContent = "";
  try {
    const response = await fetch("/api/auth/setup", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(values)
    });
    const body = await response.text();
    let result;
    try {
      result = JSON.parse(body);
    } catch {
      throw new Error(`Сервер вернул неподдерживаемый ответ (HTTP ${response.status}). Перезапустите приложение.`);
    }
    if (!response.ok) throw new Error(result.error || "Не удалось создать администратора");
    location.replace("/login.html");
  } catch (error) {
    errorMessage.textContent = error.message || "Не удалось создать администратора";
    submitButton.disabled = false;
  }
});
