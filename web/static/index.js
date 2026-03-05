function setParticipantCookie(roomId, participantId, name) {
  console.log("roomID", roomId);
  const value = JSON.stringify({ roomId, participantId, name });
  document.cookie = `yappa_participant=${encodeURIComponent(value)}; path=/; max-age=86400; SameSite=Lax`;
}

document.getElementById("createRoomForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  const roomName = document.getElementById("roomName").value.trim();
  const nickname = document.getElementById("ownerName").value.trim();

  if (!roomName || !nickname) {
    alert("Both fields are required");
    return;
  }

  try {
    const response = await fetch("/api/rooms", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ roomName, ownerName: nickname })
    });

    if (!response.ok) {
      const text = await response.text();
      alert("Failed to create room: " + text);
      return;
    }

    console.log("test: ", response);
    const data = await response.json();

    // Owner is automatically added as the first participant
    const me = Object.values(data.participants).find(p => p.name === nickname) || data.participants[0];
    console.log("sram ci na matkę", me);
    if (me) {
      setParticipantCookie(data.id, me.id.Value, me.name);
    }

    window.location.href = `/game.html?id=${data.id.Value}`;

  } catch (error) {
    console.error("Error creating room:", error);
    alert("Something went wrong");
  }
});
