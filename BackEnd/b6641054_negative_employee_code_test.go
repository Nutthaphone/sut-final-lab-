package Entity
import(
	"testing"
	"github.com/asaskavish/govalidator"
	. "github.com/onsi/gomega"
)
func EmployeeComplete2 (t *testing.T){
	g := NewWithT(t)
	employee = Employee{
	Name:		"Nutthanun Chansuriya",         
	Salary:		20000,       
	EmployeeCode:	" "	
	}

	Ok,err :=govalidator.validateStruct(Employee)
	g.Expect(ok).To(BeFalse())
	g.Expect(err).ToNot(Benil())
	g.Expect(err=Error()).To(Equal(“EmployeeCode must be 2 uppercase English letters (A-Z) followed by ‘-’ and 4 digits (0-9)”))
}