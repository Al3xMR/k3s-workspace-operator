package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type LaboratorioSpec struct {
	CorreoInstitucional      string `json:"correoInstitucional"`
	CodigoMateria            string `json:"codigoMateria"`
	Paralelo                 string `json:"paralelo"`
	Nivel                    int    `json:"nivel"`
	TiempoInactividadMinutos int    `json:"tiempoInactividadMinutos,omitempty"`
}

type LaboratorioStatus struct {
	Fase            string       `json:"fase,omitempty"`
	URLAcceso       string       `json:"urlAcceso,omitempty"`
	UltimaActividad *metav1.Time `json:"ultimaActividad,omitempty"`
}

type Laboratorio struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   LaboratorioSpec   `json:"spec,omitempty"`
	Status LaboratorioStatus `json:"status,omitempty"`
}

type LaboratorioList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Laboratorio `json:"items"`
}

func (in *LaboratorioStatus) DeepCopyInto(out *LaboratorioStatus) {
	*out = *in
	if in.UltimaActividad != nil {
		out.UltimaActividad = in.UltimaActividad.DeepCopy()
	}
}

func (in *Laboratorio) DeepCopyInto(out *Laboratorio) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	out.Spec = in.Spec
	in.Status.DeepCopyInto(&out.Status)
}

func (in *Laboratorio) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(Laboratorio)
	in.DeepCopyInto(out)
	return out
}

func (in *LaboratorioList) DeepCopyInto(out *LaboratorioList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if in.Items != nil {
		out.Items = make([]Laboratorio, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
}

func (in *LaboratorioList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(LaboratorioList)
	in.DeepCopyInto(out)
	return out
}