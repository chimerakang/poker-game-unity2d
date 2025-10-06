using System.Collections;
using System.Collections.Generic;
using UnityEngine;
using UnityEngine.SceneManagement;

/// <summary>
/// Global GUI manager for handling scene navigation and ESC key behavior.
/// Implements singleton pattern for cross-scene persistence.
/// </summary>
public class GUIManager : MonoBehaviour
{
    public static GUIManager Instance { get; private set; }

    private Stack<string> sceneStack = new Stack<string>();
    private bool showExitConfirmation = false;

    void Awake()
    {
        // Singleton pattern - ensure only one instance exists
        if (Instance != null && Instance != this)
        {
            Destroy(gameObject);
            return;
        }

        Instance = this;
        DontDestroyOnLoad(gameObject);
    }

    void Update()
    {
        // Handle ESC key based on current scene
        if (Input.GetKeyDown(KeyCode.Escape))
        {
            HandleEscapeKey();
        }
    }

    /// <summary>
    /// Handle ESC key press with context-aware behavior.
    /// </summary>
    private void HandleEscapeKey()
    {
        string currentScene = SceneManager.GetActiveScene().name;

        Debug.Log($"GUIManager: ESC pressed in scene {currentScene}");

        switch (currentScene)
        {
            case "Game":
            case "Table":
                // In game scene - show pause menu (not implemented yet)
                // For now, just log
                Debug.Log("GUIManager: Pause menu would show here (TODO)");
                // TODO: ShowPauseMenu();
                break;

            case "Menu":
            case "PlayMenu":
            case "TableSettings":
                // In menu scenes - return to previous scene
                if (sceneStack.Count > 0)
                {
                    string previousScene = sceneStack.Pop();
                    Debug.Log($"GUIManager: Returning to {previousScene}");
                    SceneManager.LoadScene(previousScene);
                }
                else
                {
                    // No previous scene - show exit confirmation
                    ShowExitConfirmationDialog();
                }
                break;

            case "MainMenu":
            case "Login":
                // In main menu - show exit confirmation
                ShowExitConfirmationDialog();
                break;

            default:
                // Unknown scene - try to go back if possible
                if (sceneStack.Count > 0)
                {
                    string previousScene = sceneStack.Pop();
                    Debug.Log($"GUIManager: Returning to {previousScene} from unknown scene");
                    SceneManager.LoadScene(previousScene);
                }
                else
                {
                    ShowExitConfirmationDialog();
                }
                break;
        }
    }

    /// <summary>
    /// Show exit confirmation dialog.
    /// </summary>
    private void ShowExitConfirmationDialog()
    {
        if (showExitConfirmation)
        {
            // Second ESC press - confirm exit
            QuitApplication();
        }
        else
        {
            // First ESC press - show confirmation message
            showExitConfirmation = true;
            Debug.Log("GUIManager: Press ESC again to quit");
            // TODO: Show UI confirmation dialog
            // For now, reset after 2 seconds
            StartCoroutine(ResetExitConfirmation());
        }
    }

    /// <summary>
    /// Reset exit confirmation after timeout.
    /// </summary>
    private IEnumerator ResetExitConfirmation()
    {
        yield return new WaitForSeconds(2f);
        showExitConfirmation = false;
    }

    /// <summary>
    /// Push current scene to stack and load new scene.
    /// </summary>
    public void PushScene(string sceneName)
    {
        string currentScene = SceneManager.GetActiveScene().name;
        sceneStack.Push(currentScene);
        Debug.Log($"GUIManager: Pushed {currentScene} to stack, loading {sceneName}");
        SceneManager.LoadScene(sceneName);
    }

    /// <summary>
    /// Pop scene from stack and load it.
    /// </summary>
    public void PopScene()
    {
        if (sceneStack.Count > 0)
        {
            string previousScene = sceneStack.Pop();
            Debug.Log($"GUIManager: Popped {previousScene} from stack");
            SceneManager.LoadScene(previousScene);
        }
        else
        {
            Debug.LogWarning("GUIManager: Scene stack is empty");
        }
    }

    /// <summary>
    /// Clear scene stack.
    /// </summary>
    public void ClearSceneStack()
    {
        sceneStack.Clear();
        Debug.Log("GUIManager: Scene stack cleared");
    }

    /// <summary>
    /// Quit the application.
    /// </summary>
    public void QuitApplication()
    {
        Debug.Log("GUIManager: Quitting application");

        #if UNITY_EDITOR
        UnityEditor.EditorApplication.isPlaying = false;
        #endif

        Application.Quit();
    }
}
