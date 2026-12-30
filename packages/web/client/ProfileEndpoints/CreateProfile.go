package ProfileEndpoints

import (
	"git.gay/gofedi/fediserv/packages/apcrypto"
	"git.gay/gofedi/fediserv/packages/db/profiles"
	"git.gay/gofedi/fediserv/packages/logger"
	"git.gay/gofedi/fediserv/packages/types"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreateProfileRequest struct {
	ProfileData types.SimpleProfileDataStub `json:"profile_data" yaml:"profile_data" xml:"ProfileData"`
}

func CreateProfile(sn string, db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req CreateProfileRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			logger.ErrorLog(logger.ClientLog{Servername: sn, CurrentOp: "CreateProfile", ClientIP: c.ClientIP()}, "Error binding JSON: %v", err)
			c.JSON(400, gin.H{"error": "Invalid request body"})
			return
		}
		logger.InfoLog(logger.ClientLog{Servername: sn, CurrentOp: "CreateProfile"}, "Received request to create profile with username %s", req.ProfileData.UserName)
		privK, pubK, kE := apcrypto.GenerateActorKeyPair(4096)
		if kE != nil {
			logger.ErrorLog(logger.ClientLog{Servername: sn, CurrentOp: "CreateProfile", ClientIP: c.ClientIP()}, "Error generating keypair: %v", kE)
			c.JSON(500, gin.H{"error": "Error generating keypair"})
		}
		pd := req.ProfileData
		pd.KeyType = "RSA4096"
		pd.PrivateKey = privK
		pd.PublicKey = pubK
		cpd, dbErr := profiles.CreateNewProfile(db, types.NewProfileData(pd))
		if dbErr != nil {
			logger.ErrorLog(logger.ClientLog{Servername: sn, CurrentOp: "CreateProfile", ClientIP: c.ClientIP()}, "Error creating profile: %v", dbErr)
			c.JSON(500, gin.H{"error": "Error creating profile"})
			return
		}
		c.JSON(201, gin.H{"message": "Profile created successfully"})
		logger.InfoLog(logger.ClientLog{Servername: sn, CurrentOp: "CreateProfile", ClientIP: c.ClientIP()}, "Profile created successfully with ID %s and username %s", cpd.ProfileId, cpd.UserName)
	}
}
