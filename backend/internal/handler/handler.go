package handler

import (
	"github.com/gin-gonic/gin"
)

// ==================== Auth ====================

func SendCode(c *gin.Context)       { c.JSON(200, gin.H{"message": "SendCode - TODO"}) }
func Login(c *gin.Context)          { c.JSON(200, gin.H{"message": "Login - TODO"}) }
func RefreshToken(c *gin.Context)   { c.JSON(200, gin.H{"message": "RefreshToken - TODO"}) }
func Logout(c *gin.Context)         { c.JSON(200, gin.H{"message": "Logout - TODO"}) }

// ==================== User ====================

func GetUserProfile(c *gin.Context)       { c.JSON(200, gin.H{"message": "GetUserProfile - TODO"}) }
func UpdateUserProfile(c *gin.Context)    { c.JSON(200, gin.H{"message": "UpdateUserProfile - TODO"}) }
func GetMemberCard(c *gin.Context)        { c.JSON(200, gin.H{"message": "GetMemberCard - TODO"}) }
func ActivateMemberCard(c *gin.Context)   { c.JSON(200, gin.H{"message": "ActivateMemberCard - TODO"}) }
func RenewMemberCard(c *gin.Context)      { c.JSON(200, gin.H{"message": "RenewMemberCard - TODO"}) }
func GetUserReviews(c *gin.Context)       { c.JSON(200, gin.H{"message": "GetUserReviews - TODO"}) }
func GetUserNotifications(c *gin.Context) { c.JSON(200, gin.H{"message": "GetUserNotifications - TODO"}) }
func GetUserFootprint(c *gin.Context)     { c.JSON(200, gin.H{"message": "GetUserFootprint - TODO"}) }

// ==================== Trip ====================

func ListTrips(c *gin.Context)        { c.JSON(200, gin.H{"message": "ListTrips - TODO"}) }
func GetTripDetail(c *gin.Context)    { c.JSON(200, gin.H{"message": "GetTripDetail - TODO"}) }
func CreateTrip(c *gin.Context)       { c.JSON(200, gin.H{"message": "CreateTrip - TODO"}) }
func CancelTrip(c *gin.Context)       { c.JSON(200, gin.H{"message": "CancelTrip - TODO"}) }
func ListTripNodes(c *gin.Context)    { c.JSON(200, gin.H{"message": "ListTripNodes - TODO"}) }
func ListTripPhotos(c *gin.Context)   { c.JSON(200, gin.H{"message": "ListTripPhotos - TODO"}) }

// ==================== Activity ====================

func ListActivities(c *gin.Context)     { c.JSON(200, gin.H{"message": "ListActivities - TODO"}) }
func GetActivityDetail(c *gin.Context)  { c.JSON(200, gin.H{"message": "GetActivityDetail - TODO"}) }
func SignupActivity(c *gin.Context)     { c.JSON(200, gin.H{"message": "SignupActivity - TODO"}) }

// ==================== Review ====================

func CreateReview(c *gin.Context) { c.JSON(200, gin.H{"message": "CreateReview - TODO"}) }

// ==================== Tool ====================

func ListTools(c *gin.Context)   { c.JSON(200, gin.H{"message": "ListTools - TODO"}) }
func BorrowTool(c *gin.Context)  { c.JSON(200, gin.H{"message": "BorrowTool - TODO"}) }

// ==================== Referral ====================

func GetReferralInfo(c *gin.Context) { c.JSON(200, gin.H{"message": "GetReferralInfo - TODO"}) }
func BindReferral(c *gin.Context)    { c.JSON(200, gin.H{"message": "BindReferral - TODO"}) }

// ==================== Butler ====================

func GetButlerProfile(c *gin.Context)      { c.JSON(200, gin.H{"message": "GetButlerProfile - TODO"}) }
func GetButlerTodayStats(c *gin.Context)    { c.JSON(200, gin.H{"message": "GetButlerTodayStats - TODO"}) }
func ListButlerOrders(c *gin.Context)       { c.JSON(200, gin.H{"message": "ListButlerOrders - TODO"}) }
func AcceptOrder(c *gin.Context)            { c.JSON(200, gin.H{"message": "AcceptOrder - TODO"}) }
func RejectOrder(c *gin.Context)            { c.JSON(200, gin.H{"message": "RejectOrder - TODO"}) }
func GetButlerOrderDetail(c *gin.Context)   { c.JSON(200, gin.H{"message": "GetButlerOrderDetail - TODO"}) }
func NodeCheckin(c *gin.Context)            { c.JSON(200, gin.H{"message": "NodeCheckin - TODO"}) }
func UploadPhoto(c *gin.Context)            { c.JSON(200, gin.H{"message": "UploadPhoto - TODO"}) }
func DeletePhoto(c *gin.Context)            { c.JSON(200, gin.H{"message": "DeletePhoto - TODO"}) }
func EditPhotoRemark(c *gin.Context)        { c.JSON(200, gin.H{"message": "EditPhotoRemark - TODO"}) }
func ReportIssue(c *gin.Context)            { c.JSON(200, gin.H{"message": "ReportIssue - TODO"}) }
func ListButlerSettlements(c *gin.Context)  { c.JSON(200, gin.H{"message": "ListButlerSettlements - TODO"}) }
func ListTraining(c *gin.Context)           { c.JSON(200, gin.H{"message": "ListTraining - TODO"}) }

// ==================== Admin ====================

func AdminLogin(c *gin.Context)            { c.JSON(200, gin.H{"message": "AdminLogin - TODO"}) }
func GetDashboard(c *gin.Context)          { c.JSON(200, gin.H{"message": "GetDashboard - TODO"}) }
func ListAdminUsers(c *gin.Context)        { c.JSON(200, gin.H{"message": "ListAdminUsers - TODO"}) }
func GetAdminUserDetail(c *gin.Context)    { c.JSON(200, gin.H{"message": "GetAdminUserDetail - TODO"}) }
func AdminMemberCardOps(c *gin.Context)    { c.JSON(200, gin.H{"message": "AdminMemberCardOps - TODO"}) }
func ListAdminOrders(c *gin.Context)       { c.JSON(200, gin.H{"message": "ListAdminOrders - TODO"}) }
func UpdateOrderStatus(c *gin.Context)     { c.JSON(200, gin.H{"message": "UpdateOrderStatus - TODO"}) }
func ListAdminButlers(c *gin.Context)      { c.JSON(200, gin.H{"message": "ListAdminButlers - TODO"}) }
func CreateAdminButler(c *gin.Context)     { c.JSON(200, gin.H{"message": "CreateAdminButler - TODO"}) }
func UpdateButlerStatus(c *gin.Context)    { c.JSON(200, gin.H{"message": "UpdateButlerStatus - TODO"}) }
func AdminAssignOrder(c *gin.Context)      { c.JSON(200, gin.H{"message": "AdminAssignOrder - TODO"}) }
func ListAdminReviews(c *gin.Context)      { c.JSON(200, gin.H{"message": "ListAdminReviews - TODO"}) }
func ProcessAppeal(c *gin.Context)         { c.JSON(200, gin.H{"message": "ProcessAppeal - TODO"}) }
func ListAdminPhotos(c *gin.Context)       { c.JSON(200, gin.H{"message": "ListAdminPhotos - TODO"}) }
func BatchDeletePhotos(c *gin.Context)     { c.JSON(200, gin.H{"message": "BatchDeletePhotos - TODO"}) }
func ListAdminActivities(c *gin.Context)   { c.JSON(200, gin.H{"message": "ListAdminActivities - TODO"}) }
func CreateAdminActivity(c *gin.Context)   { c.JSON(200, gin.H{"message": "CreateAdminActivity - TODO"}) }
func UpdateAdminActivity(c *gin.Context)   { c.JSON(200, gin.H{"message": "UpdateAdminActivity - TODO"}) }
func DeleteAdminActivity(c *gin.Context)   { c.JSON(200, gin.H{"message": "DeleteAdminActivity - TODO"}) }
func ListAdminSettlements(c *gin.Context)  { c.JSON(200, gin.H{"message": "ListAdminSettlements - TODO"}) }
func PushNotification(c *gin.Context)      { c.JSON(200, gin.H{"message": "PushNotification - TODO"}) }
func GetAdminStats(c *gin.Context)         { c.JSON(200, gin.H{"message": "GetAdminStats - TODO"}) }
