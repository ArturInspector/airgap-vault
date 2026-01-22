const encodeInput = document.getElementById("encodeInput");
const encodeOutput = document.getElementById("encodeOutput");
const encodeFormat = document.getElementById("encodeFormat");
const encodeBtn = document.getElementById("encodeBtn");
const qrImage = document.getElementById("qrImage");
const qrSize = document.getElementById("qrSize");

const decodeInput = document.getElementById("decodeInput");
const decodeOutput = document.getElementById("decodeOutput");
const decodeMeta = document.getElementById("decodeMeta");
const decodeBtn = document.getElementById("decodeBtn");

const statusEl = document.getElementById("status");

encodeBtn.addEventListener("click", async () => {
  try {
    setStatus("");
    const input = encodeInput.value.trim();
    if (!input) {
      throw new Error("Input is empty");
    }

    let base64Payload = input;
    if (encodeFormat.value === "json") {
      const parsed = JSON.parse(input);
      const canonical = JSON.stringify(parsed);
      base64Payload = toBase64(canonical);
    }

    encodeOutput.value = base64Payload;
    await renderQR(base64Payload);
  } catch (err) {
    setStatus(err.message || "Encode failed", true);
  }
});

decodeBtn.addEventListener("click", () => {
  try {
    setStatus("");
    const input = decodeInput.value.trim();
    if (!input) {
      throw new Error("Input is empty");
    }

    const jsonText = fromBase64(input);
    const parsed = JSON.parse(jsonText);
    decodeOutput.textContent = JSON.stringify(parsed, null, 2);

    decodeMeta.textContent = [
      `version: ${parsed.version || "-"}`,
      `type: ${parsed.type || "-"}`,
      `chain: ${parsed.chain || "-"}`,
      `created_at: ${parsed.created_at || "-"}`,
      `id: ${parsed.id || "-"}`,
    ].join("\n");
  } catch (err) {
    setStatus(err.message || "Decode failed", true);
  }
});

async function renderQR(data) {
  const size = parseInt(qrSize.value, 10) || 320;
  const response = await fetch("/api/qr", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ data, size }),
  });

  if (!response.ok) {
    throw new Error("QR generation failed");
  }

  const blob = await response.blob();
  qrImage.src = URL.createObjectURL(blob);
}

function toBase64(text) {
  const bytes = new TextEncoder().encode(text);
  let binary = "";
  bytes.forEach((b) => {
    binary += String.fromCharCode(b);
  });
  return btoa(binary);
}

function fromBase64(base64Text) {
  const binary = atob(base64Text);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i += 1) {
    bytes[i] = binary.charCodeAt(i);
  }
  return new TextDecoder().decode(bytes);
}

function setStatus(message, isError) {
  if (!message) {
    statusEl.textContent = "";
    statusEl.classList.remove("visible");
    return;
  }
  statusEl.textContent = message;
  statusEl.style.background = isError ? "#b91c1c" : "#111827";
  statusEl.classList.add("visible");
  setTimeout(() => {
    statusEl.classList.remove("visible");
  }, 3000);
}
