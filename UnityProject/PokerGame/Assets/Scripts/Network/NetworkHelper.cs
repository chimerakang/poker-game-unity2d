using System;
using System.Collections.Generic;
using System.Linq;
using System.Net.Sockets;
using System.Text;
using System.Threading.Tasks;

using UnityEngine;
using UnityEngine.UI;
using UnityEngine.SceneManagement;

namespace pGrServer
{
    /// <summary>
    /// Player action data structure for backend communication
    /// </summary>
    [Serializable]
    public class PlayerActionData
    {
        public string action;  // "fold", "check", "call", "raise", "bet", "all_in"
        public int amount;     // Bet amount (0 for fold/check/all_in)
    }

    /// <summary>
    /// Network helper for TCP stream communication
    /// </summary>
    public class NetworkHelper
    {
        private const int BUFFER_SIZE = 4096;

        /// <summary>
        /// Read data from network stream
        /// </summary>
        public static string ReadNetworkStream(NetworkStream stream)
        {
            try
            {
                byte[] readBuffer = new byte[BUFFER_SIZE];
                StringBuilder sb = new StringBuilder();
                int bytesRead = stream.Read(readBuffer, 0, readBuffer.Length);
                sb.AppendFormat("{0}", Encoding.UTF8.GetString(readBuffer, 0, bytesRead));

                Debug.Log($"[NetworkHelper] Received: {sb.ToString()}");
                return sb.ToString();
            }
            catch (Exception e)
            {
                Debug.LogError($"[NetworkHelper] Read error: {e.Message}");
                return null;
            }
        }

        /// <summary>
        /// Write raw string data to network stream
        /// </summary>
        public static void WriteNetworkStream(NetworkStream stream, string data)
        {
            try
            {
                byte[] message = Encoding.UTF8.GetBytes(data);
                stream.Write(message, 0, message.Length);
                stream.Flush();
                Debug.Log($"[NetworkHelper] Sent: {data}");
            }
            catch (Exception e)
            {
                Debug.LogError($"[NetworkHelper] Write error: {e.Message}");
            }
        }

        /// <summary>
        /// Send player action as JSON (new protocol)
        /// </summary>
        public static void SendPlayerAction(NetworkStream stream, string action, int amount = 0)
        {
            try
            {
                PlayerActionData actionData = new PlayerActionData
                {
                    action = action,
                    amount = amount
                };

                string json = JsonUtility.ToJson(actionData);
                WriteNetworkStream(stream, json + "\n");
            }
            catch (Exception e)
            {
                Debug.LogError($"[NetworkHelper] SendPlayerAction error: {e.Message}");
            }
        }

        /// <summary>
        /// Legacy: Send player action as numeric code (backward compatibility)
        /// Will be deprecated - use SendPlayerAction instead
        /// </summary>
        [Obsolete("Use SendPlayerAction(stream, action, amount) instead")]
        public static void SendPlayerActionLegacy(NetworkStream stream, int actionCode, int amount = 0)
        {
            string data = amount > 0 ? $"{actionCode} {amount}\n" : $"{actionCode} \n";
            WriteNetworkStream(stream, data);
        }
    }
}
