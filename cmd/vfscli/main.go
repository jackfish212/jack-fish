package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"jack-fish/pkg/vfs"

	"github.com/spf13/cobra"
)

var (
	dbPath string
	apiKey string
	vfsys  *vfs.VFS
)

var verbose int

func main() {
	// 加载 .env 文件
	loadEnv()

	// 初始化日志系统
	vfs.InitLogger()

	// 获取数据库路径
	dbPath = os.Getenv("VFS_DB_PATH")
	if dbPath == "" {
		dbPath = "./data/vfs.db"
	}
	// 转换为绝对路径
	if !filepath.IsAbs(dbPath) {
		wd, _ := os.Getwd()
		dbPath = filepath.Join(wd, dbPath)
	}

	rootCmd := &cobra.Command{
		Use:   "vfscli",
		Short: "A SQLite-based virtual filesystem CLI",
		Long:  "A command-line interface for managing a virtual filesystem with permission control, users, and groups.",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			// 设置日志级别
			vfs.SetLogLevelFromCount(verbose)
			
			vfs.Info("Starting vfscli, log level: %d", verbose)
			vfs.Debug("Database path: %s", dbPath)

			// 每个命令执行前检查 API Key
			if cmd.Name() != "help" && cmd.Name() != "version" && cmd.Name() != "init" {
				apiKey = os.Getenv("VFS_API_KEY")
				if flagAPIKey, _ := cmd.Flags().GetString("api-key"); flagAPIKey != "" {
					apiKey = flagAPIKey
				}
			}
		},
	}

	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "API Key for authentication (overrides VFS_API_KEY env)")
	rootCmd.PersistentFlags().CountVarP(&verbose, "verbose", "v", "Enable verbose logging (-v=INFO, -vv=DEBUG, -vvv=DDEBUG)")

	// 延迟初始化 VFS（在 PersistentPreRun 中）
	rootCmd.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		// 设置日志级别
		vfs.SetLogLevelFromCount(verbose)
		vfs.InitLogger()
		
		var err error
		vfsys, err = vfs.NewVFS(dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error initializing VFS: %v\n", err)
			os.Exit(1)
		}

		// 每个命令执行前检查 API Key（除了 init 和 help）
		if cmd.Name() != "help" && cmd.Name() != "version" && cmd.Name() != "init" {
			apiKey = os.Getenv("VFS_API_KEY")
			if flagAPIKey, _ := cmd.Flags().GetString("api-key"); flagAPIKey != "" {
				apiKey = flagAPIKey
			}
			
			// 获取当前用户并设置到 logger
			if apiKey != "" {
				if user, err := vfsys.GetUserByAPIKey(apiKey); err == nil {
					vfs.SetCurrentUser(user)
					vfs.Info("Authenticated as user: %s (id=%d, isRoot=%v)", user.Username, user.ID, user.IsRoot)
				} else {
					vfs.Error("Authentication failed: invalid API Key")
				}
			}
		}
		
		vfs.Info("Starting vfscli")
		vfs.Debug("Database path: %s", dbPath)
	}

	// 在命令结束时关闭 VFS
	rootCmd.PersistentPostRun = func(cmd *cobra.Command, args []string) {
		if vfsys != nil {
			vfs.Info("Closing VFS")
			vfsys.Close()
		}
	}

	// 添加子命令
	rootCmd.AddCommand(userCmd())
	rootCmd.AddCommand(groupCmd())
	rootCmd.AddCommand(mkdirCmd())
	rootCmd.AddCommand(lsCmd())
	rootCmd.AddCommand(touchCmd())
	rootCmd.AddCommand(catCmd())
	rootCmd.AddCommand(rmCmd())
	rootCmd.AddCommand(mvCmd())
	rootCmd.AddCommand(chmodCmd())
	rootCmd.AddCommand(chownCmd())
	rootCmd.AddCommand(chgrpCmd())
	rootCmd.AddCommand(findCmd())
	rootCmd.AddCommand(searchCmd())
	rootCmd.AddCommand(treeCmd())
	rootCmd.AddCommand(writeCmd())
	rootCmd.AddCommand(initCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// 获取当前用户和组
func getCurrentUser() (*vfs.User, *vfs.Group, error) {
	if apiKey == "" {
		return nil, nil, fmt.Errorf("API Key not set. Set VFS_API_KEY environment variable or use --api-key")
	}

	user, err := vfsys.GetUserByAPIKey(apiKey)
	if err != nil {
		vfs.Error("Authentication failed: invalid API Key")
		return nil, nil, fmt.Errorf("invalid API Key: %v", err)
	}
	
	// 设置当前用户到 logger（如果尚未设置）
	if vfs.GetCurrentUser() == nil {
		vfs.SetCurrentUser(user)
		vfs.Info("Authenticated as user: %s (id=%d, isRoot=%v)", user.Username, user.ID, user.IsRoot)
	}

	// 获取用户的主组（第一个组）
	groups, err := vfsys.GetUserGroups(user.ID)
	if err != nil || len(groups) == 0 {
		// 如果没有组，尝试获取 root 组
		group, err := vfsys.GetGroupByName("root")
		if err != nil {
			return nil, nil, fmt.Errorf("user has no groups")
		}
		return user, group, nil
	}

	return user, groups[0], nil
}

// user 命令
func userCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "User management commands",
	}

	// user create
	createCmd := &cobra.Command{
		Use:   "create <username>",
		Short: "Create a new user",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			username := args[0]
			key, _ := cmd.Flags().GetString("key")
			if key == "" {
				// 生成随机 API Key
				key = generateAPIKey()
			}

			user, err := vfsys.CreateUser(username, key)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error creating user: %v\n", err)
				os.Exit(1)
			}

			// 如果需要，创建用户目录
			createHome, _ := cmd.Flags().GetBool("home")
			if createHome {
				// 获取当前用户和组来创建目录
				rootUser, err := vfsys.GetUserByAPIKey(apiKey)
				if err != nil {
					rootUser = user // 使用新创建的用户
				}
				rootGroup, _ := vfsys.GetGroupByName("root")
				if rootGroup == nil {
					groups, _ := vfsys.GetUserGroups(user.ID)
					if len(groups) > 0 {
						rootGroup = groups[0]
					}
				}

				homePath := "/" + username
				if err := vfsys.Mkdir(homePath, rootUser, rootGroup, vfs.DefaultDirPerm); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: failed to create home directory: %v\n", err)
				} else {
					// 修改目录所有者为新用户
					vfsys.Chown(homePath, user.ID, rootUser, rootGroup)
					fmt.Printf("  Home:     %s\n", homePath)
				}
			}

			fmt.Printf("User created successfully:\n")
			fmt.Printf("  ID:       %d\n", user.ID)
			fmt.Printf("  Username: %s\n", user.Username)
			fmt.Printf("  API Key:  %s\n", user.APIKey)
			fmt.Printf("  Is Root:  %v\n", user.IsRoot)
		},
	}
	createCmd.Flags().String("key", "", "API Key (auto-generated if not provided)")
	createCmd.Flags().Bool("home", false, "Create home directory at /<username>")

	// user list
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all users",
		Run: func(cmd *cobra.Command, args []string) {
			users, err := vfsys.ListUsers()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error listing users: %v\n", err)
				os.Exit(1)
			}

			fmt.Printf("%-5s %-20s %-40s %-8s\n", "ID", "USERNAME", "API KEY", "ROOT")
			fmt.Println(strings.Repeat("-", 80))
			for _, u := range users {
				fmt.Printf("%-5d %-20s %-40s %-8v\n", u.ID, u.Username, u.APIKey, u.IsRoot)
			}
		},
	}

	cmd.AddCommand(createCmd)
	cmd.AddCommand(listCmd)
	return cmd
}

// group 命令
func groupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group",
		Short: "Group management commands",
	}

	// group create
	createCmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a new group",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			name := args[0]
			group, err := vfsys.CreateGroup(name)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error creating group: %v\n", err)
				os.Exit(1)
			}

			// 如果指定了用户，将用户添加到组
			userID, _ := cmd.Flags().GetInt64("user")
			if userID > 0 {
				if err := vfsys.AddUserToGroup(userID, group.ID); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: failed to add user to group: %v\n", err)
				}
			}

			fmt.Printf("Group created successfully:\n")
			fmt.Printf("  ID:   %d\n", group.ID)
			fmt.Printf("  Name: %s\n", group.Name)
		},
	}
	createCmd.Flags().Int64("user", 0, "User ID to add to this group")

	// group list
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all groups",
		Run: func(cmd *cobra.Command, args []string) {
			groups, err := vfsys.ListGroups()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error listing groups: %v\n", err)
				os.Exit(1)
			}

			fmt.Printf("%-5s %-20s\n", "ID", "NAME")
			fmt.Println(strings.Repeat("-", 30))
			for _, g := range groups {
				fmt.Printf("%-5d %-20s\n", g.ID, g.Name)
			}
		},
	}

	// group add-user
	addUserCmd := &cobra.Command{
		Use:   "add-user <user-id> <group-id>",
		Short: "Add a user to a group",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			var userID, groupID int64
			fmt.Sscanf(args[0], "%d", &userID)
			fmt.Sscanf(args[1], "%d", &groupID)

			if err := vfsys.AddUserToGroup(userID, groupID); err != nil {
				fmt.Fprintf(os.Stderr, "Error adding user to group: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("User added to group successfully")
		},
	}

	cmd.AddCommand(createCmd)
	cmd.AddCommand(listCmd)
	cmd.AddCommand(addUserCmd)
	return cmd
}

// mkdir 命令
func mkdirCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mkdir <path>",
		Short: "Create a directory",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			permStr, _ := cmd.Flags().GetString("perm")
			perm := vfs.DefaultDirPerm
			if permStr != "" {
				p, err := vfs.ParsePermission(permStr)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: invalid permission: %v\n", err)
					os.Exit(1)
				}
				perm = p
			}

			if err := vfsys.Mkdir(args[0], user, group, perm); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Directory created: %s\n", args[0])
		},
	}
	cmd.Flags().String("perm", "", "Directory permissions (default: 755)")
	return cmd
}

// ls 命令
func lsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ls [path]",
		Short: "List directory contents",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			path := "/"
			if len(args) > 0 {
				path = args[0]
			}

			long, _ := cmd.Flags().GetBool("long")

			files, err := vfsys.ListDir(path, user, group)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			if long {
				fmt.Printf("%-12s %-8s %-8s %-8s %-20s %-10s\n", "PERMS", "OWNER", "GROUP", "SIZE", "NAME", "UPDATED")
				fmt.Println(strings.Repeat("-", 80))
				for _, f := range files {
					perms := vfs.GetPermissionString(f.Permissions, f.IsDir)
					fmt.Printf("%-12s %-8s %-8s %-8d %-20s %s\n",
						perms, f.Owner, f.Group, f.Size, f.Name, f.UpdatedAt.Format("2006-01-02"))
				}
			} else {
				for _, f := range files {
					if f.IsDir {
						fmt.Printf("%s/  ", f.Name)
					} else {
						fmt.Printf("%s  ", f.Name)
					}
				}
				fmt.Println()
			}
		},
	}
	cmd.Flags().BoolP("long", "l", false, "Use long listing format")
	return cmd
}

// touch 命令
func touchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "touch <path>",
		Short: "Create an empty file",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			permStr, _ := cmd.Flags().GetString("perm")
			perm := vfs.DefaultFilePerm
			if permStr != "" {
				p, err := vfs.ParsePermission(permStr)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: invalid permission: %v\n", err)
					os.Exit(1)
				}
				perm = p
			}

			if err := vfsys.CreateFile(args[0], "", user, group, perm); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("File created: %s\n", args[0])
		},
	}
	cmd.Flags().String("perm", "", "File permissions (default: 644)")
	return cmd
}

// write 命令
func writeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "write <path> <content>",
		Short: "Write content to a file",
		Args:  cobra.MinimumNArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			permStr, _ := cmd.Flags().GetString("perm")
			perm := vfs.DefaultFilePerm
			if permStr != "" {
				p, err := vfs.ParsePermission(permStr)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: invalid permission: %v\n", err)
					os.Exit(1)
				}
				perm = p
			}

			content := strings.Join(args[1:], " ")
			if err := vfsys.CreateFile(args[0], content, user, group, perm); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("File written: %s\n", args[0])
		},
	}
	cmd.Flags().String("perm", "", "File permissions (default: 644)")
	return cmd
}

// cat 命令
func catCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "cat <path>",
		Short: "Display file content",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			content, err := vfsys.ReadFile(args[0], user, group)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Println(content)
		},
	}
}

// rm 命令
func rmCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rm <path>",
		Short: "Remove a file or directory",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			recursive, _ := cmd.Flags().GetBool("recursive")

			if err := vfsys.Delete(args[0], user, group, recursive); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Removed: %s\n", args[0])
		},
	}
	cmd.Flags().BoolP("recursive", "r", false, "Remove directories and their contents recursively")
	return cmd
}

// mv 命令
func mvCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mv <source> <destination>",
		Short: "Move or rename a file or directory",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			if err := vfsys.Move(args[0], args[1], user, group); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Moved: %s -> %s\n", args[0], args[1])
		},
	}
}

// chmod 命令
func chmodCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "chmod <permissions> <path>",
		Short: "Change file permissions",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			perm, err := vfs.ParsePermission(args[0])
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: invalid permission: %v\n", err)
				os.Exit(1)
			}

			if err := vfsys.Chmod(args[1], perm, user, group); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Permissions changed: %s\n", args[1])
		},
	}
}

// chown 命令
func chownCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "chown <user-id> <path>",
		Short: "Change file owner",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			var newOwnerID int64
			if _, err := fmt.Sscanf(args[0], "%d", &newOwnerID); err != nil {
				fmt.Fprintf(os.Stderr, "Error: invalid user ID: %v\n", err)
				os.Exit(1)
			}

			if err := vfsys.Chown(args[1], newOwnerID, user, group); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Owner changed: %s\n", args[1])
		},
	}
}

// chgrp 命令
func chgrpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "chgrp <group-id> <path>",
		Short: "Change file group",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			var newGroupID int64
			if _, err := fmt.Sscanf(args[0], "%d", &newGroupID); err != nil {
				fmt.Fprintf(os.Stderr, "Error: invalid group ID: %v\n", err)
				os.Exit(1)
			}

			if err := vfsys.Chgrp(args[1], newGroupID, user, group); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Group changed: %s\n", args[1])
		},
	}
}

// find 命令
func findCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "find <pattern>",
		Short: "Find files by name pattern",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			files, err := vfsys.FindByName(args[0], user, group)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			if len(files) == 0 {
				fmt.Println("No files found")
				return
			}

			fmt.Printf("%-8s %-8s %-12s %-8s %s\n", "OWNER", "GROUP", "PERMS", "SIZE", "NAME")
			fmt.Println(strings.Repeat("-", 60))
			for _, f := range files {
				perms := vfs.GetPermissionString(f.Permissions, f.IsDir)
				fmt.Printf("%-8s %-8s %-12s %-8d %s\n", f.Owner, f.Group, perms, f.Size, f.Name)
			}
		},
	}
}

// search 命令
func searchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <keyword>",
		Short: "Search file contents",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			files, err := vfsys.SearchContent(args[0], user, group)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			if len(files) == 0 {
				fmt.Println("No files found")
				return
			}

			fmt.Printf("%-8s %-8s %-12s %-8s %s\n", "OWNER", "GROUP", "PERMS", "SIZE", "NAME")
			fmt.Println(strings.Repeat("-", 60))
			for _, f := range files {
				perms := vfs.GetPermissionString(f.Permissions, f.IsDir)
				fmt.Printf("%-8s %-8s %-12s %-8d %s\n", f.Owner, f.Group, perms, f.Size, f.Name)
			}
		},
	}
}

// tree 命令
func treeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tree [path]",
		Short: "Display directory tree",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			user, group, err := getCurrentUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			path := "/"
			if len(args) > 0 {
				path = args[0]
			}

			tree, err := vfsys.GetTree(path, user, group)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Print(tree)
		},
	}
}

// init 命令 - 初始化根目录
func initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize the filesystem with root directory",
		Run: func(cmd *cobra.Command, args []string) {
			// 创建 root 用户（如果不存在）
			rootUser, err := vfsys.GetUserByAPIKey("root")
			if err != nil {
				rootUser, err = vfsys.CreateUser("root", "root")
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error creating root user: %v\n", err)
					os.Exit(1)
				}
				fmt.Printf("Created root user (API Key: root)\n")
			}

			// 创建 root 组（如果不存在）
			rootGroup, err := vfsys.GetGroupByName("root")
			if err != nil {
				rootGroup, err = vfsys.CreateGroup("root")
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error creating root group: %v\n", err)
					os.Exit(1)
				}
				fmt.Printf("Created root group\n")
			}

			// 将 root 用户添加到 root 组
			vfsys.AddUserToGroup(rootUser.ID, rootGroup.ID)

			// 初始化根目录
			if err := vfsys.InitRoot(rootUser, rootGroup); err != nil {
				fmt.Fprintf(os.Stderr, "Error initializing root: %v\n", err)
				os.Exit(1)
			}

			fmt.Println("Filesystem initialized successfully")
			fmt.Printf("Root user API Key: %s\n", rootUser.APIKey)
		},
	}
}

// generateAPIKey 生成随机 API Key
func generateAPIKey() string {
	// 简单的随机字符串生成
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, 32)
	for i := range result {
		result[i] = chars[i%len(chars)]
	}
	return string(result)
}

// loadEnv 加载 .env 文件
func loadEnv() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// 如果环境变量未设置，则设置
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}
}

// truncate 截断字符串
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}


