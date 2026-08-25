package api
import("net/http";"net/http/httptest";"strings";"testing";"observatory-optics-steward/internal/app")
func TestCompletedPlanQueryReturnsCompletedPlan(t *testing.T){server:=NewServer(app.NewDemo()).Routes();req:=httptest.NewRequest(http.MethodGet,"/v1/plans?state=completed",nil);res:=httptest.NewRecorder();server.ServeHTTP(res,req);body:=res.Body.String();if res.Code!=200{t.Fatalf("status=%d",res.Code)};if !strings.Contains(body,"plan-02"){t.Fatalf("completed list=%s",body)};if strings.Contains(body,"plan-01"){t.Fatalf("planned plan leaked into completed list=%s",body)}}
