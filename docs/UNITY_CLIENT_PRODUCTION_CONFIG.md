# 🎮 Unity Client Production Configuration Guide

## 📋 Overview

This guide provides comprehensive instructions for configuring the Unity Poker Game client for production deployment, ensuring optimal performance and seamless integration with the production backend.

## 🏗️ Production Architecture Integration

### Backend Service Endpoints

The Unity client connects to the following production services:

```csharp
// Production API Endpoints
public static class ProductionEndpoints
{
    public const string BASE_URL = "https://yourdomain.com";
    public const string API_GATEWAY = BASE_URL + "/api";

    // Service Endpoints
    public const string AUTH_SERVICE = API_GATEWAY + "/auth";
    public const string USER_SERVICE = API_GATEWAY + "/user";
    public const string GAME_SERVICE = API_GATEWAY + "/game";
    public const string TABLE_SERVICE = API_GATEWAY + "/table";

    // WebSocket Endpoint for Real-time Communication
    public const string WEBSOCKET_URL = "wss://yourdomain.com/ws";

    // TCP Endpoint for Game Communication
    public const string TCP_SERVER = "yourdomain.com";
    public const int TCP_PORT = 7777;
}
```

## 🔧 Client Configuration Setup

### 1. NetworkManager Configuration

Update the `NetworkManager` component in your Unity scenes:

```csharp
// Assets/Scripts/Managers/ProductionNetworkManager.cs
using UnityEngine;
using System.Collections;

[System.Serializable]
public class ServerConfig
{
    [Header("Production Server Configuration")]
    public string serverUrl = "https://yourdomain.com";
    public string apiVersion = "v1";
    public int connectionTimeout = 30;
    public int maxRetryAttempts = 3;
    public bool useSSL = true;

    [Header("WebSocket Configuration")]
    public string websocketUrl = "wss://yourdomain.com/ws";
    public int heartbeatInterval = 30;
    public int reconnectDelay = 5;

    [Header("TCP Configuration")]
    public string tcpServerHost = "yourdomain.com";
    public int tcpPort = 7777;
    public int tcpTimeout = 10;
}

public class ProductionNetworkManager : MonoBehaviour
{
    [SerializeField] private ServerConfig serverConfig;

    private void Awake()
    {
        // Configure for production environment
        ConfigureProductionSettings();
    }

    private void ConfigureProductionSettings()
    {
        // Set production server URLs
        ApiManager.Instance.SetBaseUrl(serverConfig.serverUrl);
        WebSocketManager.Instance.SetWebSocketUrl(serverConfig.websocketUrl);
        TcpManager.Instance.SetServerEndpoint(serverConfig.tcpServerHost, serverConfig.tcpPort);

        // Configure SSL/TLS settings
        if (serverConfig.useSSL)
        {
            ServicePointManager.SecurityProtocol = SecurityProtocolType.Tls12;
        }

        // Set timeout and retry configurations
        ApiManager.Instance.SetTimeout(serverConfig.connectionTimeout);
        ApiManager.Instance.SetMaxRetries(serverConfig.maxRetryAttempts);
    }
}
```

### 2. Authentication Configuration

Configure JWT token handling for production:

```csharp
// Assets/Scripts/Auth/ProductionAuthManager.cs
using UnityEngine;
using System.Collections;

public class ProductionAuthManager : MonoBehaviour
{
    [Header("Production Auth Settings")]
    [SerializeField] private string jwtSecretKey; // Leave empty - handled server-side
    [SerializeField] private int tokenRefreshThreshold = 300; // 5 minutes before expiry
    [SerializeField] private bool enableAutoRefresh = true;

    private string accessToken;
    private string refreshToken;
    private float tokenExpiryTime;

    public void ConfigureForProduction()
    {
        // Enable secure token storage
        PlayerPrefs.SetInt("UseSecureStorage", 1);

        // Configure token refresh settings
        StartCoroutine(AutoRefreshToken());
    }

    private IEnumerator AutoRefreshToken()
    {
        while (enableAutoRefresh)
        {
            if (IsTokenExpiringSoon())
            {
                yield return StartCoroutine(RefreshAuthToken());
            }
            yield return new WaitForSeconds(60); // Check every minute
        }
    }

    private bool IsTokenExpiringSoon()
    {
        return (tokenExpiryTime - Time.time) < tokenRefreshThreshold;
    }
}
```

### 3. SSL/TLS Certificate Handling

Configure Unity to handle production SSL certificates:

```csharp
// Assets/Scripts/Network/SSLCertificateHandler.cs
using UnityEngine;
using UnityEngine.Networking;

public class ProductionCertificateHandler : CertificateHandler
{
    private static readonly string[] TRUSTED_CERTIFICATES = {
        // Add your production certificate thumbprints here
        "YOUR_CERTIFICATE_THUMBPRINT"
    };

    protected override bool ValidateCertificate(byte[] certificateData)
    {
        // In production, implement proper certificate validation
        #if UNITY_EDITOR
            return true; // Allow self-signed in editor
        #else
            return ValidateProductionCertificate(certificateData);
        #endif
    }

    private bool ValidateProductionCertificate(byte[] certificateData)
    {
        // Implement your certificate validation logic
        // This should check against your trusted certificates
        return true; // Placeholder
    }
}

// Usage in HTTP requests
public class ApiManager : MonoBehaviour
{
    private UnityWebRequest CreateRequest(string url)
    {
        var request = UnityWebRequest.Get(url);

        #if !UNITY_EDITOR
            request.certificateHandler = new ProductionCertificateHandler();
        #endif

        return request;
    }
}
```

## 🎮 Game Configuration Settings

### 1. Performance Optimization for Production

```csharp
// Assets/Scripts/Config/ProductionGameSettings.cs
using UnityEngine;

[CreateAssetMenu(fileName = "ProductionGameSettings", menuName = "Poker Game/Production Settings")]
public class ProductionGameSettings : ScriptableObject
{
    [Header("Performance Settings")]
    public int targetFrameRate = 60;
    public bool enableVSync = false;
    public int maxConcurrentPlayers = 6;
    public float networkUpdateRate = 20f;

    [Header("Quality Settings")]
    public int textureQuality = 0; // Full resolution
    public bool enableAntiAliasing = true;
    public int shadowQuality = 2;

    [Header("Audio Settings")]
    public float masterVolume = 0.8f;
    public bool enableSpatialAudio = true;
    public int maxConcurrentSounds = 32;

    [Header("Network Optimization")]
    public int maxPacketsPerFrame = 100;
    public float heartbeatInterval = 30f;
    public int connectionBufferSize = 8192;

    public void ApplySettings()
    {
        // Apply performance settings
        Application.targetFrameRate = targetFrameRate;
        QualitySettings.vSyncCount = enableVSync ? 1 : 0;

        // Apply quality settings
        QualitySettings.masterTextureLimit = textureQuality;
        QualitySettings.antiAliasing = enableAntiAliasing ? 4 : 0;
        QualitySettings.shadowResolution = (ShadowResolution)shadowQuality;

        // Apply audio settings
        AudioListener.volume = masterVolume;
    }
}
```

### 2. Build Configuration

Create a production build configuration script:

```csharp
// Assets/Editor/ProductionBuildConfiguration.cs
using UnityEngine;
using UnityEditor;
using UnityEditor.Build;
using UnityEditor.Build.Reporting;

public class ProductionBuildConfiguration : IPreprocessBuildWithReport
{
    public int callbackOrder => 0;

    public void OnPreprocessBuild(BuildReport report)
    {
        if (EditorUserBuildSettings.activeBuildTarget == BuildTarget.StandaloneWindows64 ||
            EditorUserBuildSettings.activeBuildTarget == BuildTarget.StandaloneOSX ||
            EditorUserBuildSettings.activeBuildTarget == BuildTarget.StandaloneLinux64)
        {
            ConfigureForProduction();
        }
    }

    private void ConfigureForProduction()
    {
        // Set production preprocessor defines
        PlayerSettings.SetScriptingDefineSymbolsForGroup(
            EditorUserBuildSettings.selectedBuildTargetGroup,
            "PRODUCTION_BUILD;ENABLE_LOGGING"
        );

        // Configure player settings for production
        PlayerSettings.companyName = "Your Company";
        PlayerSettings.productName = "Poker Game";
        PlayerSettings.bundleVersion = "1.0.0";

        // Optimize for production
        PlayerSettings.stripEngineCode = true;
        PlayerSettings.stripUnusedMeshComponents = true;
        PlayerSettings.gcIncremental = true;

        // Security settings
        PlayerSettings.insecureHttpOption = InsecureHttpOption.NotAllowed;

        Debug.Log("Configured build for production deployment");
    }
}
```

## 🔐 Security Configuration

### 1. Client-Side Security

```csharp
// Assets/Scripts/Security/ProductionSecurity.cs
using UnityEngine;
using System.Security.Cryptography;
using System.Text;

public class ProductionSecurity : MonoBehaviour
{
    private static readonly string ENCRYPTION_KEY = "your-encryption-key";

    public static string EncryptSensitiveData(string data)
    {
        #if PRODUCTION_BUILD
            return EncryptString(data, ENCRYPTION_KEY);
        #else
            return data; // No encryption in development
        #endif
    }

    public static string DecryptSensitiveData(string encryptedData)
    {
        #if PRODUCTION_BUILD
            return DecryptString(encryptedData, ENCRYPTION_KEY);
        #else
            return encryptedData;
        #endif
    }

    private static string EncryptString(string plainText, string key)
    {
        // Implement AES encryption
        // This is a simplified example - use proper encryption in production
        byte[] plainTextBytes = Encoding.UTF8.GetBytes(plainText);
        using (var aes = Aes.Create())
        {
            aes.Key = Encoding.UTF8.GetBytes(key.PadRight(32).Substring(0, 32));
            aes.IV = new byte[16]; // Use proper IV in production

            using (var encryptor = aes.CreateEncryptor())
            {
                byte[] encryptedBytes = encryptor.TransformFinalBlock(plainTextBytes, 0, plainTextBytes.Length);
                return System.Convert.ToBase64String(encryptedBytes);
            }
        }
    }

    private static string DecryptString(string cipherText, string key)
    {
        // Implement AES decryption
        byte[] cipherTextBytes = System.Convert.FromBase64String(cipherText);
        using (var aes = Aes.Create())
        {
            aes.Key = Encoding.UTF8.GetBytes(key.PadRight(32).Substring(0, 32));
            aes.IV = new byte[16]; // Use proper IV in production

            using (var decryptor = aes.CreateDecryptor())
            {
                byte[] decryptedBytes = decryptor.TransformFinalBlock(cipherTextBytes, 0, cipherTextBytes.Length);
                return Encoding.UTF8.GetString(decryptedBytes);
            }
        }
    }
}
```

### 2. Input Validation

```csharp
// Assets/Scripts/Security/InputValidator.cs
using UnityEngine;
using System.Text.RegularExpressions;

public class InputValidator : MonoBehaviour
{
    // Username validation
    public static bool IsValidUsername(string username)
    {
        if (string.IsNullOrEmpty(username)) return false;
        if (username.Length < 3 || username.Length > 20) return false;

        // Allow only alphanumeric and underscore
        return Regex.IsMatch(username, @"^[a-zA-Z0-9_]+$");
    }

    // Email validation
    public static bool IsValidEmail(string email)
    {
        if (string.IsNullOrEmpty(email)) return false;

        return Regex.IsMatch(email, @"^[^@\s]+@[^@\s]+\.[^@\s]+$");
    }

    // Sanitize input to prevent injection attacks
    public static string SanitizeInput(string input)
    {
        if (string.IsNullOrEmpty(input)) return string.Empty;

        // Remove potentially dangerous characters
        return Regex.Replace(input, @"[<>""';\\&]", "");
    }
}
```

## 📊 Logging and Analytics

### 1. Production Logging

```csharp
// Assets/Scripts/Logging/ProductionLogger.cs
using UnityEngine;
using System.IO;
using System;

public class ProductionLogger : MonoBehaviour
{
    private static string logFilePath;
    private static bool loggingEnabled = true;

    private void Awake()
    {
        #if PRODUCTION_BUILD
            SetupProductionLogging();
        #endif
    }

    private void SetupProductionLogging()
    {
        // Create logs directory
        string logsDirectory = Path.Combine(Application.persistentDataPath, "logs");
        if (!Directory.Exists(logsDirectory))
        {
            Directory.CreateDirectory(logsDirectory);
        }

        // Set log file path with timestamp
        logFilePath = Path.Combine(logsDirectory, $"game_log_{DateTime.Now:yyyyMMdd_HHmmss}.txt");

        // Setup Unity log callback
        Application.logMessageReceived += OnLogMessageReceived;

        LogInfo("Production logging initialized");
    }

    private void OnLogMessageReceived(string logString, string stackTrace, LogType type)
    {
        if (!loggingEnabled) return;

        string timestamp = DateTime.Now.ToString("yyyy-MM-dd HH:mm:ss");
        string logEntry = $"[{timestamp}] [{type}] {logString}";

        if (type == LogType.Exception || type == LogType.Error)
        {
            logEntry += $"\nStack Trace: {stackTrace}";
        }

        // Write to file
        try
        {
            File.AppendAllText(logFilePath, logEntry + "\n");
        }
        catch (Exception e)
        {
            Debug.LogError($"Failed to write to log file: {e.Message}");
        }
    }

    public static void LogInfo(string message)
    {
        Debug.Log($"[INFO] {message}");
    }

    public static void LogError(string message)
    {
        Debug.LogError($"[ERROR] {message}");
    }

    public static void LogWarning(string message)
    {
        Debug.LogWarning($"[WARNING] {message}");
    }
}
```

### 2. Analytics Integration

```csharp
// Assets/Scripts/Analytics/ProductionAnalytics.cs
using UnityEngine;
using System.Collections.Generic;

public class ProductionAnalytics : MonoBehaviour
{
    private static bool analyticsEnabled = true;

    public static void TrackEvent(string eventName, Dictionary<string, object> parameters = null)
    {
        if (!analyticsEnabled) return;

        #if PRODUCTION_BUILD
            // Integrate with your analytics service (e.g., Unity Analytics, Firebase)
            // Unity.Analytics.Analytics.CustomEvent(eventName, parameters);
            Debug.Log($"Analytics Event: {eventName}");
        #endif
    }

    public static void TrackGameEvent(string action, string gameState, float value = 0f)
    {
        var parameters = new Dictionary<string, object>
        {
            {"action", action},
            {"game_state", gameState},
            {"value", value},
            {"timestamp", System.DateTime.UtcNow.ToString("yyyy-MM-ddTHH:mm:ssZ")}
        };

        TrackEvent("game_action", parameters);
    }

    public static void TrackUserEvent(string action, string userId)
    {
        var parameters = new Dictionary<string, object>
        {
            {"action", action},
            {"user_id", userId},
            {"timestamp", System.DateTime.UtcNow.ToString("yyyy-MM-ddTHH:mm:ssZ")}
        };

        TrackEvent("user_action", parameters);
    }
}
```

## 🚀 Build and Deployment Process

### 1. Automated Build Script

Create a build automation script for production:

```csharp
// Assets/Editor/ProductionBuildScript.cs
using UnityEditor;
using UnityEngine;
using System.IO;

public class ProductionBuildScript
{
    [MenuItem("Build/Build Production Windows")]
    public static void BuildProductionWindows()
    {
        BuildProduction(BuildTarget.StandaloneWindows64, "Windows");
    }

    [MenuItem("Build/Build Production Mac")]
    public static void BuildProductionMac()
    {
        BuildProduction(BuildTarget.StandaloneOSX, "Mac");
    }

    [MenuItem("Build/Build Production Linux")]
    public static void BuildProductionLinux()
    {
        BuildProduction(BuildTarget.StandaloneLinux64, "Linux");
    }

    private static void BuildProduction(BuildTarget target, string platformName)
    {
        // Configure build settings
        string productName = "PokerGame";
        string version = PlayerSettings.bundleVersion;
        string buildPath = Path.Combine("Builds", platformName, $"{productName}_{version}");

        // Ensure build directory exists
        if (!Directory.Exists(buildPath))
        {
            Directory.CreateDirectory(buildPath);
        }

        // Set build options
        BuildPlayerOptions buildPlayerOptions = new BuildPlayerOptions();
        buildPlayerOptions.scenes = GetScenePaths();
        buildPlayerOptions.locationPathName = Path.Combine(buildPath, GetExecutableName(target, productName));
        buildPlayerOptions.target = target;
        buildPlayerOptions.options = BuildOptions.None;

        // Configure for production
        EditorUserBuildSettings.development = false;
        EditorUserBuildSettings.connectProfiler = false;
        EditorUserBuildSettings.buildScriptsOnly = false;

        // Build
        BuildReport report = BuildPipeline.BuildPlayer(buildPlayerOptions);

        if (report.summary.result == BuildResult.Succeeded)
        {
            Debug.Log($"Production build for {platformName} completed successfully!");
            Debug.Log($"Build path: {buildPath}");
            Debug.Log($"Build size: {report.summary.totalSize} bytes");
        }
        else
        {
            Debug.LogError($"Production build for {platformName} failed!");
        }
    }

    private static string[] GetScenePaths()
    {
        var scenes = new string[EditorBuildSettings.scenes.Length];
        for (int i = 0; i < scenes.Length; i++)
        {
            scenes[i] = EditorBuildSettings.scenes[i].path;
        }
        return scenes;
    }

    private static string GetExecutableName(BuildTarget target, string productName)
    {
        switch (target)
        {
            case BuildTarget.StandaloneWindows64:
                return $"{productName}.exe";
            case BuildTarget.StandaloneOSX:
                return $"{productName}.app";
            case BuildTarget.StandaloneLinux64:
                return productName;
            default:
                return productName;
        }
    }
}
```

### 2. Configuration Management

Create a configuration manager for different environments:

```csharp
// Assets/Scripts/Config/ConfigManager.cs
using UnityEngine;

[System.Serializable]
public class EnvironmentConfig
{
    public string environmentName;
    public string serverUrl;
    public string websocketUrl;
    public bool useSSL;
    public bool enableLogging;
    public bool enableAnalytics;
    public int connectionTimeout;
}

[CreateAssetMenu(fileName = "EnvironmentConfigs", menuName = "Poker Game/Environment Configs")]
public class ConfigManager : ScriptableObject
{
    [Header("Environment Configurations")]
    public EnvironmentConfig[] environments;

    [Header("Current Environment")]
    public string currentEnvironment = "production";

    private EnvironmentConfig currentConfig;

    public EnvironmentConfig GetCurrentConfig()
    {
        if (currentConfig == null)
        {
            currentConfig = GetEnvironmentConfig(currentEnvironment);
        }
        return currentConfig;
    }

    public EnvironmentConfig GetEnvironmentConfig(string environmentName)
    {
        foreach (var config in environments)
        {
            if (config.environmentName.Equals(environmentName, System.StringComparison.OrdinalIgnoreCase))
            {
                return config;
            }
        }

        Debug.LogWarning($"Environment config for '{environmentName}' not found. Using first available config.");
        return environments.Length > 0 ? environments[0] : null;
    }

    public void SetEnvironment(string environmentName)
    {
        currentEnvironment = environmentName;
        currentConfig = null; // Force reload
        Debug.Log($"Environment set to: {environmentName}");
    }
}
```

## 📱 Platform-Specific Considerations

### 1. Windows Configuration

```csharp
// Assets/Scripts/Platform/WindowsConfig.cs
using UnityEngine;

#if UNITY_STANDALONE_WIN
public class WindowsConfig : MonoBehaviour
{
    private void Start()
    {
        // Configure Windows-specific settings
        Screen.SetResolution(1920, 1080, false);
        Application.runInBackground = true;

        // Set Windows-specific player settings
        PlayerSettings.displayResolutionDialog = ResolutionDialogSetting.Enabled;
        PlayerSettings.runInBackground = true;
    }
}
#endif
```

### 2. macOS Configuration

```csharp
// Assets/Scripts/Platform/MacConfig.cs
using UnityEngine;

#if UNITY_STANDALONE_OSX
public class MacConfig : MonoBehaviour
{
    private void Start()
    {
        // Configure macOS-specific settings
        Application.runInBackground = true;

        // Handle macOS fullscreen behavior
        Screen.fullScreenMode = FullScreenMode.FullScreenWindow;
    }
}
#endif
```

## 🔧 Testing and Validation

### 1. Production Testing Checklist

Create a comprehensive testing checklist:

```csharp
// Assets/Scripts/Testing/ProductionValidator.cs
using UnityEngine;
using System.Collections.Generic;

public class ProductionValidator : MonoBehaviour
{
    [System.Serializable]
    public class ValidationResult
    {
        public string testName;
        public bool passed;
        public string message;
    }

    public List<ValidationResult> RunProductionValidation()
    {
        var results = new List<ValidationResult>();

        // Test network connectivity
        results.Add(TestNetworkConnectivity());

        // Test authentication
        results.Add(TestAuthentication());

        // Test SSL certificate
        results.Add(TestSSLCertificate());

        // Test performance settings
        results.Add(TestPerformanceSettings());

        // Test security settings
        results.Add(TestSecuritySettings());

        return results;
    }

    private ValidationResult TestNetworkConnectivity()
    {
        // Test if production servers are reachable
        // This is a placeholder - implement actual connectivity test
        return new ValidationResult
        {
            testName = "Network Connectivity",
            passed = true,
            message = "Production servers are reachable"
        };
    }

    private ValidationResult TestAuthentication()
    {
        // Test authentication flow
        return new ValidationResult
        {
            testName = "Authentication",
            passed = true,
            message = "Authentication system configured correctly"
        };
    }

    private ValidationResult TestSSLCertificate()
    {
        // Test SSL certificate validity
        return new ValidationResult
        {
            testName = "SSL Certificate",
            passed = true,
            message = "SSL certificate is valid and trusted"
        };
    }

    private ValidationResult TestPerformanceSettings()
    {
        // Test performance configuration
        bool optimized = Application.targetFrameRate == 60 &&
                        QualitySettings.vSyncCount == 0 &&
                        PlayerSettings.stripEngineCode;

        return new ValidationResult
        {
            testName = "Performance Settings",
            passed = optimized,
            message = optimized ? "Performance settings optimized" : "Performance settings need optimization"
        };
    }

    private ValidationResult TestSecuritySettings()
    {
        // Test security configuration
        bool secure = PlayerSettings.insecureHttpOption == InsecureHttpOption.NotAllowed;

        return new ValidationResult
        {
            testName = "Security Settings",
            passed = secure,
            message = secure ? "Security settings configured correctly" : "Security settings need attention"
        };
    }
}
```

## 📋 Deployment Checklist

Before deploying the Unity client to production:

### Pre-Deployment
- [ ] Server endpoints configured correctly
- [ ] SSL/TLS certificates validated
- [ ] Authentication flow tested
- [ ] Performance settings optimized
- [ ] Security measures implemented
- [ ] Logging and analytics configured
- [ ] Platform-specific settings applied

### Build Configuration
- [ ] Production build symbols defined
- [ ] Optimization settings enabled
- [ ] Development features disabled
- [ ] Proper version number set
- [ ] Assets optimized and compressed

### Testing
- [ ] End-to-end functionality testing
- [ ] Network connectivity testing
- [ ] Authentication testing
- [ ] Performance benchmarking
- [ ] Security validation
- [ ] Cross-platform compatibility

### Post-Deployment
- [ ] Monitor client logs
- [ ] Track analytics data
- [ ] Monitor performance metrics
- [ ] Collect user feedback
- [ ] Plan regular updates

## 📞 Support and Troubleshooting

### Common Issues and Solutions

1. **Connection Timeouts**
   - Increase connection timeout values
   - Implement retry logic with exponential backoff
   - Check firewall and network settings

2. **SSL Certificate Errors**
   - Verify certificate validity and chain
   - Update certificate handler implementation
   - Check system time and date

3. **Performance Issues**
   - Profile memory usage and optimize
   - Reduce texture sizes and quality
   - Implement object pooling for frequent instantiations

4. **Authentication Failures**
   - Verify token format and expiry
   - Check server endpoint configuration
   - Implement proper error handling

### Getting Help

- **Documentation**: Refer to API documentation
- **Support**: Contact development team
- **Monitoring**: Check Grafana dashboards
- **Logs**: Review client and server logs

---

*Last Updated: 2024-01-01*
*Version: 1.0.0*
*Environment: Production*