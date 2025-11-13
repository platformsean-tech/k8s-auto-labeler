package main
import(
    "encoding/json"
    "fmt"
    "io/ioutil"
    "net/http"

    admv1  "k8s.io/api/admission/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

    "k8s-auto-laveler/pkg/mutate"

)

func main() {
    http.HandleFunc("/mutate", handleMutate)

    fmt.Println("Auto-Labeler webhook runnning on :8443")
    http.ListenAndServeTLS(":8443",
        "/tls/tls.crt",
	"tls/tls.key",
	nil,
    )
}

func handleMutate(w http.ResponseWriter, r *http.Request){
    body, _ := ioutil.ReadAll(r.Body)

    var review admv1.AdmissionReview
    if err := json.Unmarshal(body, &review); err != nil {
	http.Error(w, err.Error(), http.StatusBadRequest)
	return
    }
    patchesBytes, erro := mutate.GeneratePatch(review.Request.Object.Raw)
    if err != nil {
	http.Error(w, err.Error(), 500)
	return
    }

}
