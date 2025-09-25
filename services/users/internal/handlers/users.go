package handlers

import (
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/users"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/database"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/config"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/utils"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/auth"
)

type UserServiceImplementation struct{
	DB   *database.DBX
	Conf *config.Config
	users.UnimplementedUserServiceServer
}

func (u *UserServiceImplementation) CreateUser(ctx context.Context, r *users.CreateUserRequest) (*users.CreateUserResponse, error){
	if r.GetName() == "" || r.GetEmail() == "" || r.GetPassword() == ""{
		return nil, status.Error(codes.InvalidArgument, codes.InvalidArgument.String())
	}

	user, err := u.DB.InsertUser(ctx, r.GetName(), r.GetEmail(), r.GetPassword())
	if err != nil{
		if utils.IsDuplicateKey(err){
			return nil, status.Error(codes.AlreadyExists, codes.AlreadyExists.String())
		} else{
			return nil, status.Errorf(codes.Internal, "%v", err)
		}
	}

	response := users.CreateUserResponse{
		User: utils.ToPBUser(user),
	}

	return &response, nil
}

func (u *UserServiceImplementation) GetUserById(ctx context.Context, r *users.GetUserByIdRequest) (*users.GetUserByIdResponse, error){
	user, err := u.DB.GetUserByID(ctx, r.GetId())
	if err != nil{
		return nil, status.Error(codes.NotFound, codes.NotFound.String())
	}

	response := users.GetUserByIdResponse{
		User: utils.ToPBUser(user),
	}

	return &response, nil
}

func (u *UserServiceImplementation) GetAllUsers(ctx context.Context, r *users.GetAllUsersRequest) (*users.GetAllUsersResponse, error){	
	usersDB, err := u.DB.GetAllUsers(ctx, r.GetLimit())
	if err != nil{
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	usersPB := make([]*users.User, len(usersDB))
	for idx, user := range usersDB{
		usersPB[idx] = utils.ToPBUser(user)
	}

	response := users.GetAllUsersResponse{
		Users: usersPB,
		TotalCount: int64(len(usersPB)),
	}

	return &response, nil
}

func (u *UserServiceImplementation) LikeAMovie(ctx context.Context, r *users.LikeAMovieRequest) (*users.LikeAMovieResponse, error){
	success := u.DB.LikeAMovie(ctx, r.GetUserId(), r.GetMovieId())

	response := users.LikeAMovieResponse{
		Success: success,
	}

	return &response, nil
}

func (u *UserServiceImplementation) GetMoviesLikedByFriends(ctx context.Context, r *users.GetMoviesLikedByFriendsRequest) (*users.GetMoviesLikedByFriendsResponse, error){	
	movieIdsMap, err := u.DB.GetMoviesLikedByFriends(ctx, r.GetId())
	if err != nil{
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	movieIds, ok := movieIdsMap["recommended_movies"]
	if !ok{
		movieIds = []int32{}
	}

	response := users.GetMoviesLikedByFriendsResponse{
		MovieIds: movieIds,
	}

	return &response, nil
}

func (u *UserServiceImplementation) FollowUser(ctx context.Context, r *users.FollowUserRequest) (*users.FollowUserResponse, error){	
	success := u.DB.FollowUser(ctx, r.GetId(), r.GetFollowId())

	response := users.FollowUserResponse{
		Success: success,
	}

	return &response, nil
}

func (u *UserServiceImplementation) Login(ctx context.Context, r *users.LoginRequest) (*users.LoginResponse, error){
	user, err := u.DB.GetUserByEmail(ctx, r.GetEmail())
	if err != nil{
		return nil, status.Error(codes.NotFound, codes.NotFound.String())
	}

	err = auth.CheckPasswordHash(r.GetPassword(), user.Password)
	if err != nil{
		return nil, status.Errorf(codes.Unauthenticated, "%v", err)
	}

    token, err := auth.MakeJWT(user.Id, u.Conf.JWT_SECRET)
	if err != nil{
		return nil, status.Errorf(codes.Unauthenticated, "%v", err)
	}

	response := users.LoginResponse{
		Token: token,
	}
	
	return &response, nil
}

func NewUserService(db *database.DBX, conf *config.Config) UserServiceImplementation{
	return UserServiceImplementation{
		DB: db,
		Conf: conf, 
	}
}
