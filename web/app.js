const TARGET_SAMPLE_RATE = 16000;

const state = {
  chatId: "",
  recorder: null,
  recorderMode: "",
};

const el = {
  sessionLabel: document.querySelector("#sessionLabel"),
  newChatBtn: document.querySelector("#newChatBtn"),
  messages: document.querySelector("#messages"),
  chatForm: document.querySelector("#chatForm"),
  chatInput: document.querySelector("#chatInput"),
  chatStatus: document.querySelector("#chatStatus"),
  ttsText: document.querySelector("#ttsText"),
  speakBtn: document.querySelector("#speakBtn"),
  ttsStatus: document.querySelector("#ttsStatus"),
  ttsAudio: document.querySelector("#ttsAudio"),
  recordSttBtn: document.querySelector("#recordSttBtn"),
  stopSttBtn: document.querySelector("#stopSttBtn"),
  sttStatus: document.querySelector("#sttStatus"),
  sttTranscript: document.querySelector("#sttTranscript"),
  levelBar: document.querySelector("#levelBar"),
  recordVoiceBtn: document.querySelector("#recordVoiceBtn"),
  stopVoiceBtn: document.querySelector("#stopVoiceBtn"),
  voiceStatus: document.querySelector("#voiceStatus"),
  voiceTranscript: document.querySelector("#voiceTranscript"),
  voiceResponse: document.querySelector("#voiceResponse"),
  voiceAudio: document.querySelector("#voiceAudio"),
  movementStatus: document.querySelector("#movementStatus"),
  movementOutput: document.querySelector("#movementOutput"),
};

function setStatus(node, text, tone = "") {
  node.textContent = text;
  node.className = `status ${tone}`.trim();
}

async function readJSON(response) {
  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(data.message || `Request failed with ${response.status}`);
  }
  return data;
}

function addMessage(role, text) {
  const item = document.createElement("div");
  item.className = `message ${role}`;
  item.textContent = text;
  el.messages.appendChild(item);
  el.messages.scrollTop = el.messages.scrollHeight;
}

async function newChat() {
  setStatus(el.chatStatus, "Starting", "busy");
  const response = await fetch("/new-chat", { method: "POST" });
  const chat = await readJSON(response);
  state.chatId = chat.id;
  el.sessionLabel.textContent = `Session: ${state.chatId}`;
  el.messages.replaceChildren();
  addMessage("assistant", chat.content);
  setStatus(el.chatStatus, "Idle");
}

async function sendChat(text) {
  if (!state.chatId) {
    await newChat();
  }
  addMessage("user", text);
  setStatus(el.chatStatus, "Thinking", "busy");
  const response = await fetch(`/chat/${state.chatId}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ message: text }),
  });
  const chat = await readJSON(response);
  addMessage("assistant", chat.content);
  setStatus(el.chatStatus, "Idle");
}

async function synthesize() {
  const text = el.ttsText.value.trim();
  if (!text) {
    return;
  }
  setStatus(el.ttsStatus, "Speaking", "busy");
  const response = await fetch("/api/tts", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ text }),
  });
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    throw new Error(error.message || `TTS failed with ${response.status}`);
  }
  const blob = await response.blob();
  setAudioBlob(el.ttsAudio, blob);
  await el.ttsAudio.play().catch(() => {});
  setStatus(el.ttsStatus, "Idle");
}

function setAudioBlob(audioEl, blob) {
  if (audioEl.dataset.url) {
    URL.revokeObjectURL(audioEl.dataset.url);
  }
  const url = URL.createObjectURL(blob);
  audioEl.dataset.url = url;
  audioEl.src = url;
}

async function startRecording(mode) {
  if (state.recorder) {
    return;
  }
  const stream = await navigator.mediaDevices.getUserMedia({
    audio: {
      channelCount: 1,
      echoCancellation: true,
      noiseSuppression: true,
      autoGainControl: true,
    },
  });

  const audioContext = new AudioContext();
  const source = audioContext.createMediaStreamSource(stream);
  const processor = audioContext.createScriptProcessor(4096, 1, 1);
  const chunks = [];

  processor.onaudioprocess = (event) => {
    const input = event.inputBuffer.getChannelData(0);
    chunks.push(new Float32Array(input));
    updateLevel(input);
  };

  source.connect(processor);
  processor.connect(audioContext.destination);

  state.recorder = {
    audioContext,
    source,
    processor,
    stream,
    chunks,
    sampleRate: audioContext.sampleRate,
  };
  state.recorderMode = mode;

  if (mode === "stt") {
    el.recordSttBtn.disabled = true;
    el.stopSttBtn.disabled = false;
    setStatus(el.sttStatus, "Recording", "busy");
  } else {
    el.recordVoiceBtn.disabled = true;
    el.stopVoiceBtn.disabled = false;
    setStatus(el.voiceStatus, "Recording", "busy");
  }
}

async function stopRecording(expectedMode) {
  const recorder = state.recorder;
  if (!recorder || state.recorderMode !== expectedMode) {
    return;
  }

  state.recorder = null;
  state.recorderMode = "";

  recorder.processor.disconnect();
  recorder.source.disconnect();
  recorder.stream.getTracks().forEach((track) => track.stop());
  await recorder.audioContext.close();
  updateLevel([]);

  const pcm = encodePCM16(recorder.chunks, recorder.sampleRate, TARGET_SAMPLE_RATE);

  if (expectedMode === "stt") {
    el.recordSttBtn.disabled = false;
    el.stopSttBtn.disabled = true;
    await runSTT(pcm);
  } else {
    el.recordVoiceBtn.disabled = false;
    el.stopVoiceBtn.disabled = true;
    await runVoiceChat(pcm);
  }
}

function updateLevel(samples) {
  if (!samples.length) {
    el.levelBar.style.width = "0%";
    return;
  }
  let sum = 0;
  for (const sample of samples) {
    sum += sample * sample;
  }
  const rms = Math.sqrt(sum / samples.length);
  el.levelBar.style.width = `${Math.min(100, Math.round(rms * 220))}%`;
}

function encodePCM16(chunks, inputSampleRate, outputSampleRate) {
  const inputLength = chunks.reduce((total, chunk) => total + chunk.length, 0);
  const input = new Float32Array(inputLength);
  let offset = 0;
  for (const chunk of chunks) {
    input.set(chunk, offset);
    offset += chunk.length;
  }

  const ratio = inputSampleRate / outputSampleRate;
  const outputLength = Math.floor(input.length / ratio);
  const output = new Int16Array(outputLength);

  for (let i = 0; i < outputLength; i += 1) {
    const start = Math.floor(i * ratio);
    const end = Math.min(Math.floor((i + 1) * ratio), input.length);
    let total = 0;
    let count = 0;
    for (let j = start; j < end; j += 1) {
      total += input[j];
      count += 1;
    }
    const sample = Math.max(-1, Math.min(1, total / Math.max(1, count)));
    output[i] = sample < 0 ? sample * 0x8000 : sample * 0x7fff;
  }

  return output.buffer;
}

async function runSTT(pcm) {
  setStatus(el.sttStatus, "Transcribing", "busy");
  const response = await fetch("/api/stt", {
    method: "POST",
    headers: { "Content-Type": "application/octet-stream" },
    body: pcm,
  });
  const data = await readJSON(response);
  el.sttTranscript.textContent = data.transcript;
  setStatus(el.sttStatus, "Idle");
}

async function runVoiceChat(pcm) {
  if (!state.chatId) {
    await newChat();
  }
  setStatus(el.voiceStatus, "Thinking", "busy");
  const response = await fetch(`/api/voice-chat/${state.chatId}`, {
    method: "POST",
    headers: { "Content-Type": "application/octet-stream" },
    body: pcm,
  });
  const data = await readJSON(response);
  el.voiceTranscript.textContent = data.transcript;
  el.voiceResponse.textContent = data.response;
  addMessage("user", data.transcript);
  addMessage("assistant", data.response);
  setAudioBlob(el.voiceAudio, base64ToBlob(data.audio, data.mime_type));
  await el.voiceAudio.play().catch(() => {});
  setStatus(el.voiceStatus, "Idle");
}

function base64ToBlob(base64, mimeType) {
  const raw = atob(base64);
  const bytes = new Uint8Array(raw.length);
  for (let i = 0; i < raw.length; i += 1) {
    bytes[i] = raw.charCodeAt(i);
  }
  return new Blob([bytes], { type: mimeType });
}

async function sendMovement(direction) {
  const stopAfterMs = {
    forward: 1000,
    backward: 1000,
    left: 200,
    right: 200,
    rotate_cw: 200,
    rotate_ccw: 200,
  };

  setStatus(el.movementStatus, "Sending", "busy");
  const movementResponse = await sendMovementCommand(direction);

  if (direction === "stop") {
    el.movementOutput.textContent = JSON.stringify(movementResponse, null, 2);
    setStatus(el.movementStatus, "Idle");
    return;
  }

  const duration = stopAfterMs[direction];
  if (!duration) {
    el.movementOutput.textContent = JSON.stringify(movementResponse, null, 2);
    setStatus(el.movementStatus, "Idle");
    return;
  }

  setStatus(el.movementStatus, `Stopping in ${duration}ms`, "busy");
  await sleep(duration);
  const stopResponse = await sendMovementCommand("stop");
  el.movementOutput.textContent = JSON.stringify({
    command: movementResponse,
    stop: stopResponse,
  }, null, 2);
  setStatus(el.movementStatus, "Idle");
}

async function sendMovementCommand(direction) {
  const response = await fetch("/api/movement", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ direction }),
  });
  return readJSON(response);
}

function sleep(ms) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

function handleError(statusNode, error) {
  console.error(error);
  setStatus(statusNode, "Error", "error");
  alert(error.message || String(error));
}

el.newChatBtn.addEventListener("click", () => {
  newChat().catch((error) => handleError(el.chatStatus, error));
});

el.chatForm.addEventListener("submit", (event) => {
  event.preventDefault();
  const text = el.chatInput.value.trim();
  if (!text) {
    return;
  }
  el.chatInput.value = "";
  sendChat(text).catch((error) => handleError(el.chatStatus, error));
});

el.speakBtn.addEventListener("click", () => {
  synthesize().catch((error) => handleError(el.ttsStatus, error));
});

el.recordSttBtn.addEventListener("click", () => {
  startRecording("stt").catch((error) => handleError(el.sttStatus, error));
});

el.stopSttBtn.addEventListener("click", () => {
  stopRecording("stt").catch((error) => handleError(el.sttStatus, error));
});

el.recordVoiceBtn.addEventListener("click", () => {
  startRecording("voice").catch((error) => handleError(el.voiceStatus, error));
});

el.stopVoiceBtn.addEventListener("click", () => {
  stopRecording("voice").catch((error) => handleError(el.voiceStatus, error));
});

document.querySelectorAll("[data-direction]").forEach((button) => {
  button.addEventListener("click", () => {
    sendMovement(button.dataset.direction).catch((error) => handleError(el.movementStatus, error));
  });
});

newChat().catch((error) => handleError(el.chatStatus, error));
